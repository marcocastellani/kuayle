package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/labstack/echo/v5"
)

func (h *CommercialHandler) CardProgress(c *echo.Context) error {
	card, err := uuid.Parse(c.Param("cardId"))
	if err != nil || card == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	ctx, workspace := c.Request().Context(), middleware.GetWorkspace(c).ID
	if c.Request().Method == http.MethodGet {
		progress, err := h.service.CardProgress(ctx, workspace, card, false, nil)
		return commercialResponse(c, http.StatusOK, progress, err)
	}
	var input struct {
		Minutes json.RawMessage `json:"estimate_minutes"`
	}
	var minutes *int64
	if c.Bind(&input) != nil || json.Unmarshal(input.Minutes, &minutes) != nil {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	progress, err := h.service.EstimateCard(ctx, workspace, card, minutes)
	return commercialResponse(c, http.StatusOK, progress, err)
}
