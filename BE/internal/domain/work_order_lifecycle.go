package domain

import (
	"time"

	"github.com/google/uuid"
)

const PermWorkOrderManageStatus = "work:manage_status"

type WorkOrderStatusChange struct {
	PreviousStatus WorkOrderStatus `json:"previous_status" db:"previous_status"`
	Status         WorkOrderStatus `json:"status" db:"status"`
	ActorID        uuid.UUID       `json:"actor_id" db:"actor_id"`
	ActorName      string          `json:"actor_name,omitempty" db:"actor_name"`
	ChangedAt      time.Time       `json:"changed_at" db:"changed_at"`
}

func (s WorkOrderStatus) Valid() bool {
	switch s {
	case WorkOrderDraft, WorkOrderActive, WorkOrderSuspended, WorkOrderClosed:
		return true
	default:
		return false
	}
}

// CanTransitionTo applies to changed states. A request to set the current
// state is idempotent and creates no audit entry.
func (s WorkOrderStatus) CanTransitionTo(next WorkOrderStatus) bool {
	switch s {
	case WorkOrderDraft, WorkOrderClosed:
		return next == WorkOrderActive
	case WorkOrderActive:
		return next == WorkOrderSuspended || next == WorkOrderClosed
	case WorkOrderSuspended:
		return next == WorkOrderActive || next == WorkOrderClosed
	default:
		return false
	}
}
