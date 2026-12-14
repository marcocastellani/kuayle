package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/dto"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/kuayle/kuayle-backend/pkg/response"
	"github.com/labstack/echo/v5"
)

// TransferCardsToWorkOrder previews or applies an assignment or transfer of
// cards. A refused overrun answers 409 with the plan the caller must confirm.
func (h *CommercialHandler) TransferCardsToWorkOrder(c *echo.Context) error {
	c.Response().Header().Set("Cache-Control", "private, no-store")
	project, err := uuid.Parse(c.Param("projectId"))
	if err != nil || project == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	var input domain.WorkOrderTransferInput
	decoder := json.NewDecoder(http.MaxBytesReader(c.Response(), c.Request().Body, 64<<10))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
		return commercialError(c, service.ErrInvalidCommercial)
	}
	plan, err := h.service.TransferCardsToWorkOrder(c.Request().Context(), middleware.GetWorkspace(c).ID, project, input)
	var overrun *domain.WorkOrderOverrunError
	switch {
	case errors.As(err, &overrun):
		return c.JSON(http.StatusConflict, struct {
			Error dto.ErrorBody                `json:"error"`
			Plan  domain.WorkOrderTransferPlan `json:"plan"`
		}{dto.ErrorBody{Code: "WORK_ORDER_OVERRUN", Message: err.Error()}, overrun.Plan})
	case errors.Is(err, repository.ErrWorkOrderTransferSame):
		return response.Error(c, http.StatusConflict, "WORK_ORDER_ALREADY_ASSIGNED", err.Error())
	case err != nil:
		return cardWorkOrderError(c, err)
	}
	return response.Success(c, http.StatusOK, plan)
}

func (h *CommercialHandler) CardWorkOrderTransfers(c *echo.Context) error {
	card, err := uuid.Parse(c.Param("cardId"))
	if err != nil || card == uuid.Nil {
		return commercialError(c, sql.ErrNoRows)
	}
	records, err := h.service.CardWorkOrderTransfers(c.Request().Context(), middleware.GetWorkspace(c).ID, card)
	return commercialResponse(c, http.StatusOK, records, err)
}
