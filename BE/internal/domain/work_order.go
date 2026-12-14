package domain

import "github.com/google/uuid"

type WorkOrderStatus string

const WorkOrderModelInternal = "internal"

const (
	WorkOrderDraft     WorkOrderStatus = "draft"
	WorkOrderActive    WorkOrderStatus = "active"
	WorkOrderSuspended WorkOrderStatus = "suspended"
	WorkOrderClosed    WorkOrderStatus = "closed"
)

// WorkOrder describes one commercial commitment in a project.
type WorkOrder struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	ProjectID     uuid.UUID  `json:"project_id" db:"project_id"`
	ProjectName   string     `json:"project_name" db:"project_name"`
	ClientID      *uuid.UUID `json:"client_id,omitempty" db:"client_id"`
	ClientName    string     `json:"client_name" db:"client_name"`
	OfferID       *uuid.UUID `json:"offer_id,omitempty" db:"offer_id"`
	Code          string     `json:"code" db:"code"`
	Description   string     `json:"description" db:"description"`
	StartsOn      *string    `json:"starts_on" db:"starts_on"`
	DueOn         *string    `json:"due_on" db:"due_on"`
	Model         string     `json:"model" db:"model"`
	AmountCents   *int64     `json:"amount_cents,omitempty" db:"amount_cents"`
	BudgetMinutes *int64     `json:"budget_minutes" db:"budget_minutes"`
	// ValueCents is the order's value for the reader: the fixed amount, or an
	// hourly rate times the hours booked so far. Absent without rate access.
	ValueCents             *int64          `json:"value_cents,omitempty" db:"-"`
	AvailableMinutes       *int64          `json:"available_minutes,omitempty" db:"-"`
	ConsumedMinutes        *int64          `json:"consumed_minutes,omitempty" db:"-"`
	PlannedMinutes         *int64          `json:"planned_minutes,omitempty" db:"-"`
	BudgetStatus           string          `json:"budget_status,omitempty" db:"-"`
	ForecastOverrunMinutes int64           `json:"forecast_overrun_minutes,omitempty" db:"-"`
	BillingStatus          string          `json:"billing_status,omitempty" db:"billing_status"`
	Status                 WorkOrderStatus `json:"status" db:"status"`
	CanEdit                bool            `json:"can_edit" db:"-"`
	CanManageStatus        bool            `json:"can_manage_status" db:"-"`
}
