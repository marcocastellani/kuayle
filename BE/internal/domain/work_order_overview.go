package domain

import (
	"time"

	"github.com/google/uuid"
)

type WorkOrderManager struct {
	Name    string `json:"name" db:"name"`
	Profile string `json:"profile" db:"profile"`
}

type WorkOrderAttachment struct {
	ID         uuid.UUID `json:"id" db:"id"`
	Filename   string    `json:"filename" db:"filename"`
	UploadedAt time.Time `json:"uploaded_at" db:"uploaded_at"`
}

type WorkOrderTermsChange struct {
	PreviousModel       string    `json:"previous_model" db:"previous_model"`
	Model               string    `json:"model" db:"model"`
	PreviousAmountCents int64     `json:"previous_amount_cents" db:"previous_amount_cents"`
	AmountCents         int64     `json:"amount_cents" db:"amount_cents"`
	ActorName           *string   `json:"actor_name" db:"actor_name"`
	ChangedAt           time.Time `json:"changed_at" db:"changed_at"`
}

type WorkOrderOverview struct {
	Order            WorkOrder               `json:"order"`
	ProjectName      string                  `json:"project_name"`
	Managers         []WorkOrderManager      `json:"managers"`
	Offer            *CommercialOffer        `json:"offer,omitempty"`
	SharedDocuments  []string                `json:"shared_documents,omitempty"`
	Attachments      *[]WorkOrderAttachment  `json:"attachments,omitempty"`
	CanReadEconomics bool                    `json:"can_read_economics"`
	CanAttach        bool                    `json:"can_attach"`
	Changes          *[]WorkOrderTermsChange `json:"changes,omitempty"`
}
