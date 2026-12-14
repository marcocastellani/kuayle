package domain

import "github.com/google/uuid"

type CommercialOffer struct {
	ID            uuid.UUID `json:"id" db:"id"`
	ClientID      uuid.UUID `json:"client_id" db:"client_id"`
	Code          string    `json:"code" db:"code"`
	AcceptedOn    string    `json:"accepted_on" db:"accepted_on"`
	PurchaseOrder string    `json:"purchase_order" db:"purchase_order"`
}
type CommercialAgreement struct {
	OfferID          uuid.UUID   `json:"offer_id" db:"offer_id"`
	Model            string      `json:"model" db:"model"`
	AmountCents      int64       `json:"amount_cents" db:"amount_cents"`
	BudgetMinutes    *int64      `json:"budget_minutes" db:"budget_minutes"`
	DivisionID       *uuid.UUID  `json:"division_id" db:"division_id"`
	PrimaryContactID *uuid.UUID  `json:"primary_contact_id" db:"primary_contact_id"`
	OtherContactIDs  []uuid.UUID `json:"other_contact_ids" db:"-"`
}
type CommercialChange struct {
	RequestID        *uuid.UUID `json:"request_id,omitempty" db:"request_id"`
	ApprovedOn       string     `json:"approved_on" db:"approved_on"`
	Reference        string     `json:"reference" db:"reference"`
	Description      string     `json:"description" db:"description"`
	AmountDeltaCents int64      `json:"amount_delta_cents" db:"amount_delta_cents"`
	MinutesDelta     int64      `json:"minutes_delta" db:"minutes_delta"`
	RateCents        *int64     `json:"rate_cents" db:"rate_cents"`
	EffectiveOn      *string    `json:"effective_on" db:"effective_on"`
	ActorID          uuid.UUID  `json:"actor_id" db:"actor_id"`
	RecordedAt       string     `json:"recorded_at" db:"recorded_at"`
}
type CommercialTerms struct {
	CommercialAgreement
	CurrentAmountCents   int64              `json:"current_amount_cents"`
	CurrentBudgetMinutes *int64             `json:"current_budget_minutes"`
	Changes              []CommercialChange `json:"changes"`
	Offer                CommercialOffer    `json:"offer"`
}

type CommercialDocument struct {
	Filename string `db:"filename"`
	Body     []byte `db:"body"`
}
