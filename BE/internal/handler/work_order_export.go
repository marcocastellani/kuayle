package handler

import (
	"net/http"

	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/labstack/echo/v5"
)

func (h *CommercialHandler) ExportWorkOrders(c *echo.Context) error {
	project, err := commercialProjectScope(c)
	if err != nil {
		return commercialError(c, err)
	}
	params := c.Request().URL.Query()
	locale := params.Get("locale")
	body, err := h.service.ExportWorkOrders(c.Request().Context(), middleware.GetWorkspace(c).ID, project, workOrderListQuery(c), params["column"], locale)
	if err != nil {
		return commercialError(c, err)
	}
	filename := "work-orders.xlsx"
	if locale == "it" {
		filename = "commesse.xlsx"
	}
	c.Response().Header().Set("Cache-Control", "private, no-store")
	c.Response().Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return c.Blob(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", body)
}
