package service

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"strings"
	"unicode/utf8"
)

var ErrInvalidClient = errors.New("invalid client")

type ClientStore interface {
	List(context.Context, uuid.UUID) ([]domain.Client, error)
	Create(context.Context, uuid.UUID, domain.Client) error
}
type ClientService struct{ store ClientStore }

func NewClientService(store ClientStore) *ClientService { return &ClientService{store: store} }
func (s *ClientService) List(ctx context.Context, ws uuid.UUID) ([]domain.Client, error) {
	return s.store.List(ctx, ws)
}
func (s *ClientService) Create(ctx context.Context, ws uuid.UUID, c domain.Client) (domain.Client, error) {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" || utf8.RuneCountInString(c.Name) > 200 {
		return domain.Client{}, ErrInvalidClient
	}
	c.ID = uuid.New()
	c.Active = true
	return c, s.store.Create(ctx, ws, c)
}
