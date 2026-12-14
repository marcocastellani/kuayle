package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/kuayle/kuayle-backend/pkg/response"
	"github.com/labstack/echo/v5"
)

func (h *CommercialHandler) CardTimeEntries(c *echo.Context) error {
	card, err := uuid.Parse(c.Param("cardId"))
	if err != nil || card == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	ctx, workspace := c.Request().Context(), middleware.GetWorkspace(c).ID
	if c.Request().Method == http.MethodGet {
		entries, err := h.service.ListCardTime(ctx, workspace, card)
		return commercialResponse(c, http.StatusOK, entries, err)
	}

	var input domain.CardTimeInput
	decoder := json.NewDecoder(http.MaxBytesReader(c.Response(), c.Request().Body, 32<<10))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	entry, err := h.service.AddCardTime(ctx, workspace, card, input)
	switch {
	case errors.Is(err, repository.ErrWorkOrderInactive):
		return response.Error(c, http.StatusConflict, "WORK_ORDER_INACTIVE", err.Error())
	case errors.Is(err, repository.ErrCardTimeReplay):
		return response.Error(c, http.StatusConflict, "CARD_TIME_CONFLICT", err.Error())
	default:
		return commercialResponse(c, http.StatusCreated, entry, err)
	}
}
