package domain

type CardProgress struct {
	EstimateMinutes      *int64 `json:"estimate_minutes"`
	ConsumedMinutes      int64  `json:"consumed_minutes"`
	BudgetStatus         string `json:"budget_status,omitempty"`
	OrderBudgetMinutes   *int64 `json:"order_budget_minutes,omitempty"`
	OrderConsumedMinutes *int64 `json:"order_consumed_minutes,omitempty"`
	OrderBudgetStatus    string `json:"order_budget_status,omitempty"`
	CanPlan              bool   `json:"can_plan"`
}

func BudgetConsumptionStatus(consumed int64, budget *int64) string {
	switch {
	case budget == nil:
		return ""
	case consumed > *budget:
		return "over_budget"
	case *budget > 0 && consumed*5 >= *budget*4:
		return "attention"
	default:
		return "regular"
	}
}
