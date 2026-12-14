package domain

import (
	"database/sql/driver"
	"encoding/json"
)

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

type WorkOrderListPreferences struct {
	WorkOrderListQuery
	Columns []string `json:"columns"`
	GroupBy string   `json:"group_by"`
}

func (p WorkOrderListPreferences) Value() (driver.Value, error) {
	data, err := json.Marshal(p)
	return string(data), err
}

func (p *WorkOrderListPreferences) Scan(value any) error {
	return scanJSON(value, p)
}
