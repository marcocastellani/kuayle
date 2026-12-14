package handler

import (
	"database/sql"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/kuayle/kuayle-backend/pkg/response"
	"github.com/labstack/echo/v5"
)

type CommercialHandler struct{ service *service.CommercialService }

func NewCommercialHandler(s *service.CommercialService) *CommercialHandler {
	return &CommercialHandler{service: s}
}

func commercialError(c *echo.Context, err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, repository.ErrInternalProjectCommercial):
		return response.Error(c, http.StatusConflict, "INTERNAL_PROJECT_COMMERCIAL_TERMS", err.Error())
	case errors.Is(err, repository.ErrCommercialOfferNotLinked):
		return response.Error(c, http.StatusConflict, "OFFER_NOT_LINKED", err.Error())
	case errors.Is(err, repository.ErrWorkOrderBillingAmount):
		return response.Error(c, 409, "WORK_ORDER_BILLING_AMOUNT", err.Error())
	case errors.Is(err, sql.ErrNoRows):
		return response.NotFound(c, "Commercial resource")
	case errors.Is(err, service.ErrInvalidCommercial), errors.Is(err, repository.ErrCommercialTerms):
		return response.Error(c, 400, "BAD_REQUEST", err.Error())
	case errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "commercial_work_orders_code_idx":
		return response.Error(c, 409, "WORK_ORDER_CODE_CONFLICT", "Work order code already exists")
	case errors.Is(err, repository.ErrCommercialReplay), errors.As(err, &pg) && pg.Code == "23505":
		return response.Error(c, 409, "CONFLICT", "Commercial record already exists")
	default:
		return roleError(c, err)
	}
}

func commercialResponse(c *echo.Context, status int, data any, err error) error {
	c.Response().Header().Set("Cache-Control", "private, no-store")
	if err != nil {
		return commercialError(c, err)
	}
	return response.Success(c, status, data)
}

func (h *CommercialHandler) ListOffers(c *echo.Context) error {
	scope, err := commercialProjectScope(c)
	if err != nil {
		return commercialError(c, err)
	}
	offers, err := h.service.ListOffers(c.Request().Context(), middleware.GetWorkspace(c).ID, scope)
	return commercialResponse(c, http.StatusOK, offers, err)
}
func (h *CommercialHandler) CreateOffer(c *echo.Context) error {
	var offer domain.CommercialOffer
	if c.Bind(&offer) != nil {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	offer, err := h.service.CreateOffer(c.Request().Context(), middleware.GetWorkspace(c).ID, offer)
	return commercialResponse(c, http.StatusCreated, offer, err)
}
func (h *CommercialHandler) CreateAgreement(c *echo.Context) error {
	project, err := uuid.Parse(c.Param("projectId"))
	if err != nil || project == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	var input struct {
		domain.CommercialAgreement
		NewOffer *domain.CommercialOffer `json:"new_offer"`
	}
	if c.Bind(&input) != nil {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	agreement, err := h.service.CreateAgreement(c.Request().Context(), middleware.GetWorkspace(c).ID, project, input.CommercialAgreement, input.NewOffer)
	return commercialResponse(c, http.StatusCreated, agreement, err)
}
func (h *CommercialHandler) GetTerms(c *echo.Context) error {
	project, err := uuid.Parse(c.Param("projectId"))
	if err != nil || project == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	terms, err := h.service.GetTerms(c.Request().Context(), middleware.GetWorkspace(c).ID, project)
	return commercialResponse(c, http.StatusOK, terms, err)
}
func (h *CommercialHandler) AddChange(c *echo.Context) error {
	project, err := uuid.Parse(c.Param("projectId"))
	if err != nil || project == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	var change domain.CommercialChange
	if c.Bind(&change) != nil {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	change, err = h.service.AddChange(c.Request().Context(), middleware.GetWorkspace(c).ID, project, change)
	return commercialResponse(c, http.StatusCreated, change, err)
}

func offerDocumentParams(c *echo.Context) (uuid.UUID, string, error) {
	offer, err := uuid.Parse(c.Param("offerId"))
	kind := c.Param("kind")
	if err != nil || offer == uuid.Nil || (kind != "offer" && kind != "order") {
		return uuid.Nil, "", sql.ErrNoRows
	}
	return offer, kind, nil
}

func (h *CommercialHandler) PutDocument(c *echo.Context) error {
	offer, kind, err := offerDocumentParams(c)
	if err != nil {
		return commercialError(c, err)
	}
	doc, err := readCommercialUpload(c)
	if err != nil {
		return commercialError(c, err)
	}
	scope, err := commercialProjectScope(c)
	if err != nil {
		return commercialError(c, err)
	}
	if err = h.service.PutDocument(c.Request().Context(), middleware.GetWorkspace(c).ID, offer, scope, kind, doc); err != nil {
		return commercialError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func readCommercialUpload(c *echo.Context) (domain.CommercialDocument, error) {
	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, domain.MaxUploadSize+64*1024)
	file, err := c.FormFile("file")
	if c.Request().MultipartForm != nil {
		defer c.Request().MultipartForm.RemoveAll()
	}
	if err != nil {
		return domain.CommercialDocument{}, service.ErrInvalidCommercial
	}
	name := strings.TrimSpace(file.Filename)
	if name == "" || len(name) > 240 || strings.ContainsAny(name, "\\/\r\n\x00") || file.Size <= 0 || file.Size > domain.MaxUploadSize {
		return domain.CommercialDocument{}, service.ErrInvalidCommercial
	}
	src, err := file.Open()
	if err != nil {
		return domain.CommercialDocument{}, err
	}
	defer src.Close()
	contents, err := io.ReadAll(io.LimitReader(src, domain.MaxUploadSize+1))
	if err != nil {
		return domain.CommercialDocument{}, err
	}
	if len(contents) == 0 || len(contents) > domain.MaxUploadSize {
		return domain.CommercialDocument{}, service.ErrInvalidCommercial
	}
	return domain.CommercialDocument{Filename: name, Body: contents}, nil
}

func (h *CommercialHandler) GetDocument(c *echo.Context) error {
	c.Response().Header().Set("Cache-Control", "private, no-store")
	offer, kind, err := offerDocumentParams(c)
	if err != nil {
		return commercialError(c, err)
	}
	scope, err := commercialProjectScope(c)
	if err != nil {
		return commercialError(c, err)
	}
	doc, err := h.service.GetDocument(c.Request().Context(), middleware.GetWorkspace(c).ID, offer, scope, kind)
	return commercialDownload(c, doc, err)
}

func commercialDownload(c *echo.Context, doc domain.CommercialDocument, err error) error {
	c.Response().Header().Set("Cache-Control", "private, no-store")
	if err != nil {
		return commercialError(c, err)
	}
	c.Response().Header().Set("X-Content-Type-Options", "nosniff")
	c.Response().Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": doc.Filename}))
	return c.Blob(http.StatusOK, "application/octet-stream", doc.Body)
}

func (h *CommercialHandler) Access(c *echo.Context) error {
	var project uuid.UUID
	if raw := c.QueryParam("project_id"); raw != "" {
		var err error
		project, err = uuid.Parse(raw)
		if err != nil || project == uuid.Nil {
			return commercialError(c, service.ErrInvalidCommercial)
		}
	}
	access, err := h.service.CommercialAccess(c.Request().Context(), middleware.GetWorkspace(c).ID, project)
	return commercialResponse(c, http.StatusOK, access, err)
}

func commercialProjectScope(c *echo.Context) (uuid.UUID, error) {
	raw := c.QueryParam("project_id")
	if raw == "" {
		return uuid.Nil, nil
	}
	scope, err := uuid.Parse(raw)
	if err != nil || scope == uuid.Nil {
		return uuid.Nil, sql.ErrNoRows
	}
	return scope, nil
}
