package service

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

func validWorkOrderListQuery(query domain.WorkOrderListQuery) bool {
	statuses := []domain.WorkOrderStatus{"", domain.WorkOrderDraft, domain.WorkOrderActive, domain.WorkOrderSuspended, domain.WorkOrderClosed}
	if !slices.Contains(statuses, query.Status) ||
		!slices.Contains([]string{"", "fixed", "hourly", "internal"}, query.Model) ||
		!slices.Contains([]string{"", "active", "attention", "over_budget", "suspended", "closed"}, query.Quick) ||
		!slices.Contains([]string{"", "code", "amount_desc", "due_on", "available"}, query.Sort) ||
		len(query.Client) > 400 || len(query.Search) > 400 || len(query.Billing) > 32 {
		return false
	}
	if query.ClientID != "" {
		if id, err := uuid.Parse(query.ClientID); err != nil || id == uuid.Nil {
			return false
		}
	}
	if strings.IndexFunc(query.Billing, func(r rune) bool { return (r < 'a' || r > 'z') && r != '_' }) >= 0 {
		return false
	}
	return (query.From == "" || commercialDate(query.From)) &&
		(query.To == "" || commercialDate(query.To)) &&
		(query.From == "" || query.To == "" || query.From <= query.To)
}

func workOrderInPeriod(order domain.WorkOrder, from, to string) bool {
	if from == "" && to == "" {
		return true
	}

	start, due := order.StartsOn, order.DueOn
	if start == nil {
		start = due
	}
	if due == nil {
		due = start
	}
	return start != nil && (from == "" || *due >= from) && (to == "" || *start <= to)
}

func workOrderMatches(order domain.WorkOrder, query domain.WorkOrderListQuery) bool {
	return (query.ClientID == "" || order.ClientID != nil && order.ClientID.String() == query.ClientID) &&
		strings.Contains(strings.ToLower(order.ClientName), query.Client) &&
		(strings.Contains(strings.ToLower(order.Code), query.Search) || strings.Contains(strings.ToLower(order.Description), query.Search)) &&
		(query.Status == "" || order.Status == query.Status) &&
		(!query.HideClosed || order.Status != domain.WorkOrderClosed) &&
		(query.Model == "" || order.Model == query.Model) &&
		(query.Billing == "" || order.BillingStatus == query.Billing) &&
		workOrderInPeriod(order, query.From, query.To)
}

func compareNullableOrderField[T cmp.Ordered](left, right *T, descending bool) int {
	switch {
	case left == nil && right == nil:
		return 0
	case left == nil:
		return 1
	case right == nil:
		return -1
	case descending:
		return cmp.Compare(*right, *left)
	default:
		return cmp.Compare(*left, *right)
	}
}

// A fixed price is an order amount. Hourly rates have a different unit and
// cannot be ordered or accumulated as amounts.
func workOrderFixedAmount(order domain.WorkOrder) *int64 {
	if order.Model == "fixed" {
		return order.AmountCents
	}
	return nil
}

// ListFilteredWorkOrders returns only rows the current user can read,
// including when requested by the spreadsheet export.
func (s *CommercialService) ListFilteredWorkOrders(ctx context.Context, ws, project uuid.UUID, query domain.WorkOrderListQuery) ([]domain.WorkOrder, error) {
	selection, err := s.SelectWorkOrders(ctx, ws, project, query)
	return selection.Orders, err
}

func quickWorkOrderMatches(order domain.WorkOrder, quick string) bool {
	switch quick {
	case "":
		return true
	case "attention", "over_budget":
		return order.BudgetStatus == quick
	default:
		return string(order.Status) == quick
	}
}

func countWorkOrder(counts *domain.WorkOrderQuickCounts, order domain.WorkOrder) {
	counts.All++
	switch order.Status {
	case domain.WorkOrderActive:
		counts.Active++
	case domain.WorkOrderSuspended:
		counts.Suspended++
	case domain.WorkOrderClosed:
		counts.Closed++
	}
	switch order.BudgetStatus {
	case "attention":
		counts.Attention++
	case "over_budget":
		counts.OverBudget++
	}
}

// SelectWorkOrders filters only the authorized projection. Quick counts apply
// to the same ordinary filters before the chosen quick filter narrows rows.
func (s *CommercialService) SelectWorkOrders(ctx context.Context, ws, project uuid.UUID, query domain.WorkOrderListQuery) (domain.WorkOrderSelection, error) {
	var selection domain.WorkOrderSelection
	if !validWorkOrderListQuery(query) {
		return selection, ErrInvalidCommercial
	}
	orders, err := s.ListWorkOrders(ctx, ws, project)
	if err != nil {
		return selection, err
	}
	if query.ClientID != "" {
		query.ClientID = uuid.MustParse(query.ClientID).String()
	}
	query.Client = strings.ToLower(strings.TrimSpace(query.Client))
	query.Search = strings.ToLower(strings.TrimSpace(query.Search))
	filtered := make([]domain.WorkOrder, 0, len(orders))
	for _, order := range orders {
		if !workOrderMatches(order, query) {
			continue
		}
		countWorkOrder(&selection.Counts, order)
		if quickWorkOrderMatches(order, query.Quick) {
			filtered = append(filtered, order)
		}
	}
	switch query.Sort {
	case "amount_desc":
		slices.SortStableFunc(filtered, func(left, right domain.WorkOrder) int {
			return compareNullableOrderField(workOrderFixedAmount(left), workOrderFixedAmount(right), true)
		})
	case "due_on":
		slices.SortStableFunc(filtered, func(left, right domain.WorkOrder) int {
			return compareNullableOrderField(left.DueOn, right.DueOn, false)
		})
	case "available":
		slices.SortStableFunc(filtered, func(left, right domain.WorkOrder) int {
			return compareNullableOrderField(left.AvailableMinutes, right.AvailableMinutes, false)
		})
	}
	selection.Orders = filtered
	return selection, nil
}

func validWorkOrderListPreferences(prefs domain.WorkOrderListPreferences) bool {
	columns := []string{"description", "project", "model", "due_on", "amount", "available", "billing", "progress", "planned"}
	if (prefs.GroupBy != "" && prefs.GroupBy != "none" && prefs.GroupBy != "client") ||
		!validWorkOrderListQuery(prefs.WorkOrderListQuery) || len(prefs.Columns) > len(columns) {
		return false
	}
	seen := map[string]bool{}
	for _, column := range prefs.Columns {
		if seen[column] || !slices.Contains(columns, column) {
			return false
		}
		seen[column] = true
	}
	return true
}
