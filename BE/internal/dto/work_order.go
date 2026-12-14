package dto

import (
	"encoding/json"

	"github.com/google/uuid"
)

type WorkOrderCreateRequest struct {
	ProjectID     uuid.UUID  `json:"project_id"`
	ClientID      uuid.UUID  `json:"client_id"`
	OfferID       *uuid.UUID `json:"offer_id"`
	Code          string     `json:"code"`
	Description   string     `json:"description"`
	StartsOn      *string    `json:"starts_on"`
	DueOn         *string    `json:"due_on"`
	Model         string     `json:"model"`
	AmountCents   *int64     `json:"amount_cents"`
	BudgetMinutes *int64     `json:"budget_minutes"`
}

type WorkOrderUpdateRequest struct {
	ProjectID     *uuid.UUID               `json:"project_id"`
	ClientID      *uuid.UUID               `json:"client_id"`
	OfferID       OptionalValue[uuid.UUID] `json:"offer_id"`
	Code          *string                  `json:"code"`
	Description   *string                  `json:"description"`
	StartsOn      OptionalString           `json:"starts_on"`
	DueOn         OptionalString           `json:"due_on"`
	Model         *string                  `json:"model"`
	AmountCents   *int64                   `json:"amount_cents"`
	BudgetMinutes OptionalValue[int64]     `json:"budget_minutes"`
}

type OptionalValue[T any] struct {
	Value *T
	Set   bool
}

func (v *OptionalValue[T]) UnmarshalJSON(data []byte) error {
	v.Set = true
	return json.Unmarshal(data, &v.Value)
}
