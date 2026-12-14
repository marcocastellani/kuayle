package domain

import (
	"database/sql/driver"
	"encoding/json"
)

// WorkOrderListQuery selects rows already authorized for the current requester.
type WorkOrderListQuery struct {
	Client string `json:"client"`
	// ClientID selects one customer exactly, e.g. for its history.
	ClientID   string          `json:"client_id,omitempty"`
	Search     string          `json:"q"`
	Status     WorkOrderStatus `json:"status"`
	From       string          `json:"from"`
	To         string          `json:"to"`
	Model      string          `json:"model"`
	Billing    string          `json:"billing_status"`
	HideClosed bool            `json:"hide_closed"`
	Quick      string          `json:"quick"`
	Sort       string          `json:"sort"`
}

type WorkOrderQuickCounts struct {
	All        int `json:"all"`
	Active     int `json:"active"`
	Attention  int `json:"attention"`
	OverBudget int `json:"over_budget"`
	Suspended  int `json:"suspended"`
	Closed     int `json:"closed"`
}

type WorkOrderSelection struct {
	Orders []WorkOrder          `json:"orders"`
	Counts WorkOrderQuickCounts `json:"counts"`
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
