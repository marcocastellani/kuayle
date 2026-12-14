package handler

import (
	"net/http"

	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/labstack/echo/v5"
)

func (h *CommercialHandler) ListWorkOrderActivities(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return commercialError(c, err)
	}
	activities, err := h.service.ListWorkOrderActivities(c.Request().Context(), middleware.GetWorkspace(c).ID, id)
	return commercialResponse(c, http.StatusOK, activities, err)
}

func (h *CommercialHandler) WorkOrderActuals(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return commercialError(c, err)
	}
	actuals, err := h.service.GetWorkOrderActuals(c.Request().Context(), middleware.GetWorkspace(c).ID, id, c.QueryParam("from"), c.QueryParam("to"))
	return commercialResponse(c, http.StatusOK, actuals, err)
}
