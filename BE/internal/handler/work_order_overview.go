package handler

import (
	"database/sql"
	"net/http"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/labstack/echo/v5"
)

func (h *CommercialHandler) GetWorkOrderOverview(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return commercialError(c, err)
	}
	overview, err := h.service.GetWorkOrderOverview(c.Request().Context(), middleware.GetWorkspace(c).ID, id)
	return commercialResponse(c, http.StatusOK, overview, err)
}

func (h *CommercialHandler) AddWorkOrderDocument(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return commercialError(c, err)
	}
	document, err := readCommercialUpload(c)
	if err != nil {
		return commercialError(c, err)
	}
	attachment, err := h.service.AddWorkOrderDocument(c.Request().Context(), middleware.GetWorkspace(c).ID, id, document)
	return commercialResponse(c, http.StatusCreated, attachment, err)
}

func (h *CommercialHandler) GetWorkOrderDocument(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return commercialError(c, err)
	}
	documentID, err := uuid.Parse(c.Param("documentId"))
	if err != nil || documentID == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	doc, err := h.service.GetWorkOrderDocument(c.Request().Context(), middleware.GetWorkspace(c).ID, id, documentID)
	return commercialDownload(c, doc, err)
}
