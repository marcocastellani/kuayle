package domain

import "github.com/google/uuid"

const PermWorkOrderAssign = "work:assign"

type WorkOrderReference struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	Code        string          `json:"code" db:"code"`
	ClientID    *uuid.UUID      `json:"client_id,omitempty" db:"client_id"`
	ClientName  string          `json:"client_name" db:"client_name"`
	Description string          `json:"description" db:"description"`
	Status      WorkOrderStatus `json:"status" db:"status"`
}

type CardWorkOrder struct {
	WorkOrder *WorkOrderReference `json:"work_order"`
	CanAssign bool                `json:"can_assign"`
}
