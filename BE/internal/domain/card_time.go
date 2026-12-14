package domain

import "github.com/google/uuid"

type CardTimeInput struct {
	RequestID uuid.UUID `json:"request_id"`
	WorkedOn  string    `json:"worked_on"`
	Minutes   int       `json:"minutes"`
	Note      string    `json:"note"`
}

type CardTimeEntry struct {
	BudgetExceeded bool      `json:"budget_exceeded,omitempty" db:"-"`
	ID             uuid.UUID `json:"id" db:"id"`
	WorkOrderID    uuid.UUID `json:"work_order_id" db:"work_order_id"`
	WorkedOn       string    `json:"worked_on" db:"worked_on"`
	Minutes        int       `json:"minutes" db:"minutes"`
	Note           string    `json:"note" db:"note"`
}
