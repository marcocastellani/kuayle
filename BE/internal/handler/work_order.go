package handler

import (
	"database/sql"
	"net/http"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/dto"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/labstack/echo/v5"
)

func workOrderID(c *echo.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("workOrderId"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, sql.ErrNoRows
	}
	return id, nil
}

func workOrderListQuery(c *echo.Context) domain.WorkOrderListQuery {
	return domain.WorkOrderListQuery{
		Client: c.QueryParam("client"), ClientID: c.QueryParam("client_id"), Search: c.QueryParam("q"), Status: domain.WorkOrderStatus(c.QueryParam("status")),
		From: c.QueryParam("from"), To: c.QueryParam("to"), Model: c.QueryParam("model"),
		Billing: c.QueryParam("billing_status"), HideClosed: c.QueryParam("hide_closed") == "true",
		Sort: c.QueryParam("sort"), Quick: c.QueryParam("quick"),
	}
}

func (h *CommercialHandler) ListWorkOrders(c *echo.Context) error {
	project, err := commercialProjectScope(c)
	if err != nil {
		return commercialError(c, err)
	}
	query := workOrderListQuery(c)
	selection, err := h.service.SelectWorkOrders(c.Request().Context(), middleware.GetWorkspace(c).ID, project, query)
	if c.QueryParam("include_counts") == "true" {
		return commercialResponse(c, http.StatusOK, selection, err)
	}
	return commercialResponse(c, http.StatusOK, selection.Orders, err)
}

func (h *CommercialHandler) GetWorkOrder(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return commercialError(c, err)
	}
	order, err := h.service.GetWorkOrder(c.Request().Context(), middleware.GetWorkspace(c).ID, id)
	return commercialResponse(c, http.StatusOK, order, err)
}

func (h *CommercialHandler) CreateWorkOrder(c *echo.Context) error {
	var input dto.WorkOrderCreateRequest
	if c.Bind(&input) != nil {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	order, err := h.service.CreateWorkOrder(c.Request().Context(), middleware.GetWorkspace(c).ID, input)
	return commercialResponse(c, http.StatusCreated, order, err)
}

func (h *CommercialHandler) UpdateWorkOrder(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return commercialError(c, err)
	}
	var input dto.WorkOrderUpdateRequest
	if c.Bind(&input) != nil {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	order, err := h.service.UpdateWorkOrder(c.Request().Context(), middleware.GetWorkspace(c).ID, id, input)
	return commercialResponse(c, http.StatusOK, order, err)
}
