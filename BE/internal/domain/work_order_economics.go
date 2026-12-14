package domain

const (
	WorkOrderUnbilled        = "unbilled"
	WorkOrderPartiallyBilled = "partially_billed"
	WorkOrderBilled          = "billed"
	WorkOrderNotBillable     = "not_billable"
)

type WorkOrderEconomics struct {
	BudgetMinutes     *int64 `json:"budget_minutes"`
	RevenueCents      *int64 `json:"revenue_cents,omitempty"`
	CostCents         *int64 `json:"cost_cents,omitempty"`
	MarginCents       *int64 `json:"margin_cents,omitempty"`
	BilledMinutes     *int64 `json:"billed_minutes,omitempty"`
	BillingStatus     string `json:"billing_status,omitempty"`
	CanReadCosts      bool   `json:"can_read_costs"`
	CanEditCost       bool   `json:"can_edit_cost"`
	CanConfirmBilling bool   `json:"can_confirm_billing"`
}

type WorkOrderEconomicsUpdate struct {
	CostCents     *int64
	ChangeCost    bool
	Billing       *string
	BilledMinutes *int64
}
