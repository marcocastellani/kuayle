package domain

import "github.com/google/uuid"

type Client struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Active    bool      `json:"active" db:"active"`
	Code      *string   `json:"code" db:"code"`
	VATNumber *string   `json:"vat_number" db:"vat_number"`
	Notes     *string   `json:"notes" db:"notes"`
}
