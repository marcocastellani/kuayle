package domain

import "github.com/google/uuid"

type WorkOrderStatus string

const (
	WorkOrderDraft     WorkOrderStatus = "draft"
	WorkOrderActive    WorkOrderStatus = "active"
	WorkOrderSuspended WorkOrderStatus = "suspended"
	WorkOrderClosed    WorkOrderStatus = "closed"
)

// WorkOrder describes one commercial commitment in a project.
type WorkOrder struct {
	ID               uuid.UUID       `json:"id" db:"id"`
	ProjectID        uuid.UUID       `json:"project_id" db:"project_id"`
	ClientID         uuid.UUID       `json:"client_id" db:"client_id"`
	ClientName       string          `json:"client_name" db:"client_name"`
	OfferID          *uuid.UUID      `json:"offer_id,omitempty" db:"offer_id"`
	Code             string          `json:"code" db:"code"`
	Description      string          `json:"description" db:"description"`
	StartsOn         *string         `json:"starts_on" db:"starts_on"`
	DueOn            *string         `json:"due_on" db:"due_on"`
	Model            string          `json:"model" db:"model"`
	AmountCents      *int64          `json:"amount_cents,omitempty" db:"amount_cents"`
	BudgetMinutes    *int64          `json:"budget_minutes" db:"budget_minutes"`
	AvailableMinutes *int64          `json:"available_minutes,omitempty" db:"-"`
	BillingStatus    string          `json:"billing_status,omitempty" db:"-"`
	Status           WorkOrderStatus `json:"status" db:"status"`
	CanEdit          bool            `json:"can_edit" db:"-"`
	CanManageStatus  bool            `json:"can_manage_status" db:"-"`
}
