package domain

import (
	"time"

	"github.com/google/uuid"
)

// WorkOrderTransferMode says which hours follow a card to its new work order.
// Remaining moves only future work. Unbilled also moves the unbilled hours
// booked on the card's current work order; earlier orders keep their hours.
type WorkOrderTransferMode string

const (
	WorkOrderTransferRemaining WorkOrderTransferMode = "remaining"
	WorkOrderTransferUnbilled  WorkOrderTransferMode = "unbilled"
)

func (m WorkOrderTransferMode) Valid() bool {
	return m == WorkOrderTransferRemaining || m == WorkOrderTransferUnbilled
}

// MaxWorkOrderTransferCards bounds one bulk assignment or transfer.
const MaxWorkOrderTransferCards = 200

type WorkOrderTransferInput struct {
	CardIDs        []uuid.UUID           `json:"card_ids"`
	DestinationID  uuid.UUID             `json:"destination_id"`
	Mode           WorkOrderTransferMode `json:"mode"`
	Preview        bool                  `json:"preview"`
	ConfirmOverrun bool                  `json:"confirm_overrun"`
	Reason         string                `json:"reason"`
}

type WorkOrderTransferCard struct {
	CardID             uuid.UUID           `json:"card_id"`
	Identifier         string              `json:"identifier"`
	Title              string              `json:"title"`
	Source             *WorkOrderReference `json:"source"`
	TransferredMinutes int64               `json:"transferred_minutes"`
	RetainedMinutes    int64               `json:"retained_minutes"`
	RemainingMinutes   int64               `json:"remaining_minutes"`
}

// WorkOrderTransferSkip is a selected card already on the destination: it is
// left unchanged and gets no history row.
type WorkOrderTransferSkip struct {
	CardID     uuid.UUID `json:"card_id"`
	Identifier string    `json:"identifier"`
	Title      string    `json:"title"`
}

// WorkOrderTransferPlan is both the preview and the applied result.
// CommitmentMinutes is what the destination takes on: the moved hours plus the
// planned remainder of open cards. OverrunMinutes is the destination's
// forecast overrun after the transfer, zero without a budget.
type WorkOrderTransferPlan struct {
	Destination        WorkOrderReference      `json:"destination"`
	Mode               WorkOrderTransferMode   `json:"mode"`
	Cards              []WorkOrderTransferCard `json:"cards"`
	Skipped            []WorkOrderTransferSkip `json:"skipped"`
	TransferredMinutes int64                   `json:"transferred_minutes"`
	RetainedMinutes    int64                   `json:"retained_minutes"`
	RemainingMinutes   int64                   `json:"remaining_minutes"`
	CommitmentMinutes  int64                   `json:"commitment_minutes"`
	AvailableMinutes   *int64                  `json:"available_minutes,omitempty"`
	OverrunMinutes     int64                   `json:"overrun_minutes"`
	Applied            bool                    `json:"applied"`
}

// WorkOrderOverrunError refuses a transfer that would overrun the destination
// budget until the caller confirms it. Nothing is changed.
type WorkOrderOverrunError struct{ Plan WorkOrderTransferPlan }

func (e *WorkOrderOverrunError) Error() string {
	return "the transfer exceeds the destination work order's available hours"
}

type WorkOrderTransferRecord struct {
	ID                 uuid.UUID             `json:"id" db:"id"`
	CardID             uuid.UUID             `json:"card_id" db:"issue_id"`
	SourceID           *uuid.UUID            `json:"source_id" db:"source_work_order_id"`
	SourceCode         *string               `json:"source_code" db:"source_code"`
	DestinationID      uuid.UUID             `json:"destination_id" db:"destination_work_order_id"`
	DestinationCode    string                `json:"destination_code" db:"destination_code"`
	Mode               WorkOrderTransferMode `json:"mode" db:"mode"`
	TransferredMinutes int64                 `json:"transferred_minutes" db:"transferred_minutes"`
	RetainedMinutes    int64                 `json:"retained_minutes" db:"retained_minutes"`
	Reason             string                `json:"reason" db:"reason"`
	ActorID            uuid.UUID             `json:"actor_id" db:"actor_id"`
	ActorName          string                `json:"actor_name" db:"actor_name"`
	ChangedAt          time.Time             `json:"changed_at" db:"changed_at"`
}
