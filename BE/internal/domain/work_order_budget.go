package domain

import (
	"time"

	"github.com/google/uuid"
)

type WorkOrderBudget struct {
	OriginalMinutes *int64                    `json:"original_minutes"`
	BudgetMinutes   *int64                    `json:"budget_minutes"`
	CanEdit         bool                      `json:"can_edit"`
	Revisions       []WorkOrderBudgetRevision `json:"revisions"`
}

type WorkOrderBudgetRevision struct {
	PreviousMinutes *int64    `json:"previous_minutes" db:"previous_minutes"`
	BudgetMinutes   *int64    `json:"budget_minutes" db:"budget_minutes"`
	Reason          string    `json:"reason" db:"reason"`
	ActorID         uuid.UUID `json:"actor_id" db:"actor_id"`
	ActorName       string    `json:"actor_name" db:"actor_name"`
	RecordedAt      time.Time `json:"recorded_at" db:"recorded_at"`
}

type ProjectBudget struct {
	OperatingMinutes  *int64 `json:"operating_minutes" db:"operating_minutes"`
	CommercialMinutes int64  `json:"commercial_minutes" db:"commercial_minutes"`
	UncoveredMinutes  *int64 `json:"uncovered_minutes"`
	CanEdit           bool   `json:"can_edit"`
}
