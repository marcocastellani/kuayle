package handler

import (
	"net/http"

	"github.com/kuayle/kuayle-backend/internal/dto"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/labstack/echo/v5"
)

func (h *CommercialHandler) WorkOrderEconomics(c *echo.Context) error {
	id, err := workOrderID(c)
	if err != nil {
		return commercialError(c, err)
	}
	ctx, ws := c.Request().Context(), middleware.GetWorkspace(c).ID
	if c.Request().Method == http.MethodPatch {
		var input dto.WorkOrderEconomicsRequest
		if c.Bind(&input) != nil {
			return commercialError(c, service.ErrInvalidCommercial)
		}
		result, err := h.service.UpdateWorkOrderEconomics(ctx, ws, id, input)
		return commercialResponse(c, http.StatusOK, result, err)
	}
	result, err := h.service.GetWorkOrderEconomics(ctx, ws, id)
	return commercialResponse(c, http.StatusOK, result, err)
}
