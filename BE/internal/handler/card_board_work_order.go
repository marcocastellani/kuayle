package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/labstack/echo/v5"
)

func (h *IssueHandler) CardWorkOrderIndicators(c *echo.Context) error {
	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, 12*1024)
	var req struct {
		CardIDs []uuid.UUID `json:"card_ids"`
	}
	if err := c.Bind(&req); err != nil {
		return commercialResponse(c, http.StatusOK, nil, service.ErrInvalidCommercial)
	}
	indicators, err := h.issueSvc.CardWorkOrderIndicators(c.Request().Context(), middleware.GetWorkspace(c).ID, req.CardIDs)
	return commercialResponse(c, http.StatusOK, indicators, err)
}
