package handler

import (
	"errors"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/kuayle/kuayle-backend/pkg/response"
	"github.com/labstack/echo/v5"
	"net/http"
)

type ClientHandler struct{ service *service.ClientService }

func NewClientHandler(s *service.ClientService) *ClientHandler { return &ClientHandler{service: s} }
func (h *ClientHandler) List(c *echo.Context) error {
	items, err := h.service.List(c.Request().Context(), middleware.GetWorkspace(c).ID)
	if err != nil {
		return roleError(c, err)
	}
	return response.Success(c, http.StatusOK, items)
}
func (h *ClientHandler) Create(c *echo.Context) error {
	var item domain.Client
	if err := c.Bind(&item); err != nil {
		return response.Error(c, http.StatusBadRequest, "BAD_REQUEST", "Invalid request body")
	}
	item, err := h.service.Create(c.Request().Context(), middleware.GetWorkspace(c).ID, item)
	if errors.Is(err, service.ErrInvalidClient) {
		return response.Error(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	}
	if err != nil {
		return roleError(c, err)
	}
	return response.Success(c, http.StatusCreated, item)
}
