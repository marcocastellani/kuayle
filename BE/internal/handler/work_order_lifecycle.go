package handler

import (
	"errors"
	"net/http"

	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/kuayle/kuayle-backend/pkg/response"
	"github.com/labstack/echo/v5"
)

func workOrderLifecycleError(c *echo.Context, err error) error {
	c.Response().Header().Set("Cache-Control", "private, no-store")
	switch {
	case errors.Is(err, repository.ErrWorkOrderStatusTransition):
		return response.Error(c, http.StatusConflict, "WORK_ORDER_STATUS_TRANSITION", err.Error())
	case errors.Is(err, repository.ErrWorkOrderHasMovements):
		return response.Error(c, http.StatusConflict, "WORK_ORDER_HAS_MOVEMENTS", err.Error())
	default:
		return commercialError(c, err)
	}
}

func (h *CommercialHandler) SetWorkOrderStatus(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return workOrderLifecycleError(c, err)
	}
	var input struct {
		Status domain.WorkOrderStatus `json:"status"`
	}
	if err = c.Bind(&input); err != nil {
		return workOrderLifecycleError(c, service.ErrInvalidCommercial)
	}
	order, err := h.service.SetWorkOrderStatus(c.Request().Context(), middleware.GetWorkspace(c).ID, id, input.Status)
	if err != nil {
		return workOrderLifecycleError(c, err)
	}
	return commercialResponse(c, http.StatusOK, order, nil)
}

func (h *CommercialHandler) WorkOrderStatusHistory(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return workOrderLifecycleError(c, err)
	}
	history, err := h.service.WorkOrderStatusHistory(c.Request().Context(), middleware.GetWorkspace(c).ID, id)
	return commercialResponse(c, http.StatusOK, history, err)
}

func (h *CommercialHandler) DeleteWorkOrderDraft(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return workOrderLifecycleError(c, err)
	}
	if err = h.service.DeleteWorkOrderDraft(c.Request().Context(), middleware.GetWorkspace(c).ID, id); err != nil {
		return workOrderLifecycleError(c, err)
	}
	c.Response().Header().Set("Cache-Control", "private, no-store")
	return c.NoContent(http.StatusNoContent)
}
