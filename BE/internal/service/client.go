package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

var ErrInvalidClient = errors.New("invalid client")

type ClientStore interface {
	ListDivisions(context.Context, uuid.UUID, uuid.UUID) ([]domain.ClientDivision, error)
	ListContacts(context.Context, uuid.UUID, uuid.UUID) ([]domain.ClientContact, error)
	SaveDivision(context.Context, uuid.UUID, uuid.UUID, domain.ClientDivision, bool) error
	SaveContact(context.Context, uuid.UUID, uuid.UUID, domain.ClientContact, bool) error
	List(context.Context, uuid.UUID) ([]domain.Client, error)
	Create(context.Context, uuid.UUID, domain.Client) error
	Update(context.Context, uuid.UUID, domain.Client) error
}
type ClientService struct{ store ClientStore }

func NewClientService(store ClientStore) *ClientService { return &ClientService{store: store} }
func (s *ClientService) List(ctx context.Context, ws uuid.UUID) ([]domain.Client, error) {
	return s.store.List(ctx, ws)
}
func normalizeClient(c *domain.Client) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" || utf8.RuneCountInString(c.Name) > 200 {
		return ErrInvalidClient
	}
	for _, field := range []struct {
		value *string
		max   int
	}{{c.Code, 200}, {c.VATNumber, 100}, {c.Notes, 4000}} {
		if field.value != nil {
			*field.value = strings.TrimSpace(*field.value)
			if utf8.RuneCountInString(*field.value) > field.max {
				return ErrInvalidClient
			}
		}
	}
	return nil
}

func (s *ClientService) Create(ctx context.Context, ws uuid.UUID, c domain.Client) (domain.Client, error) {
	if err := normalizeClient(&c); err != nil {
		return domain.Client{}, err
	}
	c.ID = uuid.New()
	c.Active = true
	return c, s.store.Create(ctx, ws, c)
}

func (s *ClientService) Update(ctx context.Context, ws uuid.UUID, c domain.Client) (domain.Client, error) {
	if err := normalizeClient(&c); err != nil {
		return domain.Client{}, err
	}
	return c, s.store.Update(ctx, ws, c)
}

func (s *ClientService) ListDivisions(ctx context.Context, ws, client uuid.UUID) ([]domain.ClientDivision, error) {
	return s.store.ListDivisions(ctx, ws, client)
}
func (s *ClientService) ListContacts(ctx context.Context, ws, client uuid.UUID) ([]domain.ClientContact, error) {
	return s.store.ListContacts(ctx, ws, client)
}
func (s *ClientService) SaveDivision(ctx context.Context, ws, client uuid.UUID, item domain.ClientDivision, create bool) (domain.ClientDivision, error) {
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" || len(item.Name) > 200 || len(item.Description) > 4000 {
		return item, ErrInvalidClient
	}
	if create {
		item.ID = uuid.New()
	}
	return item, s.store.SaveDivision(ctx, ws, client, item, create)
}
func (s *ClientService) SaveContact(ctx context.Context, ws, client uuid.UUID, item domain.ClientContact, create bool) (domain.ClientContact, error) {
	item.FirstName = strings.TrimSpace(item.FirstName)
	item.LastName = strings.TrimSpace(item.LastName)
	item.Email = strings.TrimSpace(item.Email)
	if item.FirstName == "" || item.LastName == "" || len(item.FirstName) > 200 || len(item.LastName) > 200 || len(item.Role) > 200 || len(item.Phone) > 100 || len(item.Email) > 254 {
		return item, ErrInvalidClient
	}
	if item.Email != "" {
		addr, err := mail.ParseAddress(item.Email)
		if err != nil || addr.Address != item.Email {
			return item, ErrInvalidClient
		}
	}
	if create {
		item.ID = uuid.New()
	}
	return item, s.store.SaveContact(ctx, ws, client, item, create)
}
