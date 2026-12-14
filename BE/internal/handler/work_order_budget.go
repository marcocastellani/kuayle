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

func (h *CommercialHandler) ProjectBudget(c *echo.Context) error {
	project, err := uuid.Parse(c.Param("projectId"))
	if err != nil || project == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	ctx, workspace := c.Request().Context(), middleware.GetWorkspace(c).ID
	if c.Request().Method == http.MethodGet {
		budget, err := h.service.ProjectBudget(ctx, workspace, project, false, nil)
		return commercialResponse(c, http.StatusOK, budget, err)
	}
	var input struct {
		Minutes json.RawMessage `json:"operating_minutes"`
	}
	var minutes *int64
	if c.Bind(&input) != nil || json.Unmarshal(input.Minutes, &minutes) != nil {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	budget, err := h.service.SetProjectBudget(ctx, workspace, project, minutes)
	return commercialResponse(c, http.StatusOK, budget, err)
}

func (h *CommercialHandler) WorkOrderBudget(c *echo.Context) error {
	order, err := uuid.Parse(c.Param("workOrderId"))
	if err != nil || order == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	ctx, workspace := c.Request().Context(), middleware.GetWorkspace(c).ID
	if c.Request().Method == http.MethodGet {
		budget, err := h.service.WorkOrderBudget(ctx, workspace, order, nil)
		return commercialResponse(c, http.StatusOK, budget, err)
	}
	var input struct {
		Minutes json.RawMessage `json:"budget_minutes"`
		Reason  string          `json:"reason"`
	}
	var minutes *int64
	if c.Bind(&input) != nil || json.Unmarshal(input.Minutes, &minutes) != nil {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	budget, err := h.service.ReviseWorkOrderBudget(ctx, workspace, order, minutes, input.Reason)
	return commercialResponse(c, http.StatusOK, budget, err)
}
