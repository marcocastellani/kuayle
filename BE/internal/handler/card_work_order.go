package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/kuayle/kuayle-backend/pkg/response"
	"github.com/labstack/echo/v5"
)

func cardWorkOrderError(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, repository.ErrCardWorkOrderInactive):
		return response.Error(c, http.StatusConflict, "WORK_ORDER_INACTIVE", err.Error())
	case errors.Is(err, repository.ErrCardWorkOrderAssigned):
		return response.Error(c, http.StatusConflict, "WORK_ORDER_ALREADY_ASSIGNED", err.Error())
	case errors.Is(err, repository.ErrCardWorkOrderProject):
		return response.Error(c, http.StatusConflict, "WORK_ORDER_PROJECT_REQUIRED", err.Error())
	default:
		return commercialError(c, err)
	}
}

func createIssueWorkOrderError(c *echo.Context, err error, workOrderID *uuid.UUID) error {
	switch {
	case errors.Is(err, repository.ErrRoleGrant), errors.Is(err, repository.ErrCardWorkOrderInactive), errors.Is(err, repository.ErrCardWorkOrderProject):
		return cardWorkOrderError(c, err)
	case workOrderID != nil && errors.Is(err, sql.ErrNoRows):
		return cardWorkOrderError(c, err)
	default:
		return response.Error(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	}
}

func (h *IssueHandler) CardWorkOrder(c *echo.Context) error {
	c.Response().Header().Set("Cache-Control", "private, no-store")
	cardID, err := uuid.Parse(c.Param("cardId"))
	if err != nil || cardID == uuid.Nil {
		return cardWorkOrderError(c, sql.ErrNoRows)
	}
	var destination *uuid.UUID
	if c.Request().Method == http.MethodPatch {
		var req struct {
			WorkOrderID uuid.UUID `json:"work_order_id"`
		}
		if c.Bind(&req) != nil || req.WorkOrderID == uuid.Nil {
			return cardWorkOrderError(c, service.ErrInvalidCommercial)
		}
		destination = &req.WorkOrderID
	}
	order, err := h.issueSvc.CardWorkOrder(c.Request().Context(), middleware.GetWorkspace(c).ID, cardID, destination)
	if err != nil {
		return cardWorkOrderError(c, err)
	}
	return commercialResponse(c, http.StatusOK, order, nil)
}
