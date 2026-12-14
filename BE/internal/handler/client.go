package handler

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/kuayle/kuayle-backend/pkg/response"
	"github.com/labstack/echo/v5"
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

func (h *ClientHandler) Update(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("clientId"))
	if err != nil {
		return response.NotFound(c, "Client")
	}
	var item domain.Client
	if err = c.Bind(&item); err != nil {
		return response.Error(c, http.StatusBadRequest, "BAD_REQUEST", "Invalid request body")
	}
	item.ID = id
	item, err = h.service.Update(c.Request().Context(), middleware.GetWorkspace(c).ID, item)
	if errors.Is(err, service.ErrInvalidClient) {
		return response.Error(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	}
	if err != nil {
		return roleError(c, err)
	}
	return response.Success(c, http.StatusOK, item)
}

func clientDirectoryResponse(c *echo.Context, status int, data any, err error) error {
	if errors.Is(err, service.ErrInvalidClient) {
		return response.Error(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	}
	return commercialResponse(c, status, data, err)
}
func (h *ClientHandler) Divisions(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("clientId"))
	if err != nil {
		return response.NotFound(c, "Client")
	}
	if c.Request().Method == http.MethodGet {
		data, err := h.service.ListDivisions(c.Request().Context(), middleware.GetWorkspace(c).ID, id)
		return clientDirectoryResponse(c, http.StatusOK, data, err)
	}
	var item domain.ClientDivision
	if c.Bind(&item) != nil {
		return clientDirectoryResponse(c, 0, nil, service.ErrInvalidClient)
	}
	create := c.Request().Method == http.MethodPost
	status := http.StatusCreated
	if !create {
		status = http.StatusOK
		item.ID, err = uuid.Parse(c.Param("divisionId"))
		if err != nil {
			return response.NotFound(c, "Division")
		}
	}
	data, err := h.service.SaveDivision(c.Request().Context(), middleware.GetWorkspace(c).ID, id, item, create)
	return clientDirectoryResponse(c, status, data, err)
}
func (h *ClientHandler) Contacts(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("clientId"))
	if err != nil {
		return response.NotFound(c, "Client")
	}
	if c.Request().Method == http.MethodGet {
		data, err := h.service.ListContacts(c.Request().Context(), middleware.GetWorkspace(c).ID, id)
		return clientDirectoryResponse(c, http.StatusOK, data, err)
	}
	var item domain.ClientContact
	if c.Bind(&item) != nil {
		return clientDirectoryResponse(c, 0, nil, service.ErrInvalidClient)
	}
	create := c.Request().Method == http.MethodPost
	status := http.StatusCreated
	if !create {
		status = http.StatusOK
		item.ID, err = uuid.Parse(c.Param("contactId"))
		if err != nil {
			return response.NotFound(c, "Contact")
		}
	}
	data, err := h.service.SaveContact(c.Request().Context(), middleware.GetWorkspace(c).ID, id, item, create)
	return clientDirectoryResponse(c, status, data, err)
}
