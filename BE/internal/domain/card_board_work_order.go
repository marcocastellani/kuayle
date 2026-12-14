package domain

import "github.com/google/uuid"

type CardWorkOrderIndicator struct {
	CardID    uuid.UUID           `json:"card_id"`
	WorkOrder *WorkOrderReference `json:"work_order"`
}
