package dto

type WorkOrderEconomicsRequest struct {
	CostCents     OptionalValue[int64] `json:"cost_cents"`
	BillingStatus *string              `json:"billing_status"`
	BilledMinutes *int64               `json:"billed_minutes"`
}
