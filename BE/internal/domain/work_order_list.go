package domain

// WorkOrderListQuery selects rows already authorized for the current requester.
type WorkOrderListQuery struct {
	Client     string          `json:"client"`
	Search     string          `json:"q"`
	Status     WorkOrderStatus `json:"status"`
	From       string          `json:"from"`
	To         string          `json:"to"`
	Model      string          `json:"model"`
	Billing    string          `json:"billing_status"`
	HideClosed bool            `json:"hide_closed"`
	Sort       string          `json:"sort"`
}
