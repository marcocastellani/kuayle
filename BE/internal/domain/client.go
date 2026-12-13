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

type ClientDivision struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
}
type ClientContact struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	DivisionID *uuid.UUID `json:"division_id" db:"division_id"`
	FirstName  string     `json:"first_name" db:"first_name"`
	LastName   string     `json:"last_name" db:"last_name"`
	Role       string     `json:"role" db:"role"`
	Email      string     `json:"email" db:"email"`
	Phone      string     `json:"phone" db:"phone"`
}
