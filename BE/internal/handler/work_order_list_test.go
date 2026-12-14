package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
)

type workOrderListStore struct {
	service.CommercialStore
	orders []domain.WorkOrder
}

func (s workOrderListStore) ListWorkOrders(_ context.Context, _, projectID uuid.UUID) ([]domain.WorkOrder, error) {
	out := []domain.WorkOrder{}
	for _, order := range s.orders {
		if projectID == uuid.Nil || order.ProjectID == projectID {
			out = append(out, order)
		}
	}
	return out, nil
}

func TestWorkOrderListClientAndOrderSearch(t *testing.T) {
	workspaceID, firstProject, secondProject := uuid.New(), uuid.New(), uuid.New()
	store := workOrderListStore{}
	for index := 0; index < 100; index++ {
		order := domain.WorkOrder{
			ID: uuid.New(), ProjectID: secondProject, ClientName: "Beta", Code: fmt.Sprintf("WORK-%03d", index),
			Description: "Acme competitor", Status: domain.WorkOrderDraft,
		}
		if index%2 == 0 {
			order.ProjectID, order.ClientName, order.Description = firstProject, "Studio Acme", "Delivery"
		}
		store.orders = append(store.orders, order)
	}
	h := NewCommercialHandler(service.NewCommercialService(store))
	e := echo.New()

	query := func(params string) []domain.WorkOrder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/work-orders?"+params, nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.Set("workspace", &domain.Workspace{ID: workspaceID})
		require.NoError(t, h.ListWorkOrders(c))
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var orders []domain.WorkOrder
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &orders))
		return orders
	}

	orders := query("client=acme")
	require.Len(t, orders, 50)
	require.Equal(t, "WORK-000", orders[0].Code)
	require.Equal(t, "WORK-098", orders[49].Code)
	seen := map[uuid.UUID]struct{}{}
	for _, order := range orders {
		require.Equal(t, "Studio Acme", order.ClientName)
		seen[order.ID] = struct{}{}
	}
	require.Len(t, seen, 50)
	orders = query("q=acme")
	require.Len(t, orders, 50)
	require.Equal(t, "Beta", orders[0].ClientName)
	require.Empty(t, query("client=acme&project_id="+secondProject.String()))
	orders = query("client=acme&q=WORK-098&project_id=" + firstProject.String())
	require.Len(t, orders, 1)
	require.Equal(t, "WORK-098", orders[0].Code)
}

func TestWorkOrderListCombinesFiltersAndSortsOnlyVisibleAmounts(t *testing.T) {
	workspaceID, projectID := uuid.New(), uuid.New()
	dates := func(start, due string) (*string, *string) { return &start, &due }
	low, high := int64(20000), int64(80000)
	juneStart, juneDue := dates("2026-06-01", "2026-06-30")
	julyStart, julyDue := dates("2026-07-01", "2026-07-30")
	store := workOrderListStore{orders: []domain.WorkOrder{
		{ID: uuid.New(), ProjectID: projectID, Code: "A", Status: domain.WorkOrderActive, Model: "fixed", StartsOn: juneStart, DueOn: juneDue, AmountCents: &low},
		{ID: uuid.New(), ProjectID: projectID, Code: "B", Status: domain.WorkOrderActive, Model: "fixed", StartsOn: juneStart, DueOn: juneDue, AmountCents: &high},
		{ID: uuid.New(), ProjectID: projectID, Code: "C", Status: domain.WorkOrderClosed, Model: "fixed", StartsOn: juneStart, DueOn: juneDue, AmountCents: &high},
		{ID: uuid.New(), ProjectID: projectID, Code: "D", Status: domain.WorkOrderActive, Model: "hourly", StartsOn: juneStart, DueOn: juneDue, AmountCents: &high},
		{ID: uuid.New(), ProjectID: projectID, Code: "E", Status: domain.WorkOrderActive, Model: "fixed", StartsOn: julyStart, DueOn: julyDue, AmountCents: &high},
		{ID: uuid.New(), ProjectID: projectID, Code: "F", Status: domain.WorkOrderActive, Model: "fixed", StartsOn: juneStart, DueOn: juneDue},
	}}
	h := NewCommercialHandler(service.NewCommercialService(store))
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/work-orders?model=fixed&hide_closed=true&from=2026-06-15&to=2026-06-28&sort=amount_desc", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("workspace", &domain.Workspace{ID: workspaceID})
	require.NoError(t, h.ListWorkOrders(c))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var orders []domain.WorkOrder
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &orders))
	require.Len(t, orders, 3)
	require.Equal(t, "B", orders[0].Code)
	require.Equal(t, "A", orders[1].Code)
	require.Equal(t, "F", orders[2].Code)
	require.Nil(t, orders[2].AmountCents)
}

func TestWorkOrderQuickFiltersCountIndependentActualBudgetStatus(t *testing.T) {
	workspaceID, projectID := uuid.New(), uuid.New()
	store := workOrderListStore{orders: []domain.WorkOrder{
		{ID: uuid.New(), ProjectID: projectID, Code: "COM-OVER", ClientName: "Studio", Status: domain.WorkOrderActive, BudgetStatus: "over_budget"},
		{ID: uuid.New(), ProjectID: projectID, Code: "COM-ATTENTION", ClientName: "Studio", Status: domain.WorkOrderActive, BudgetStatus: "attention"},
		{ID: uuid.New(), ProjectID: projectID, Code: "COM-FORECAST", ClientName: "Studio", Status: domain.WorkOrderActive, BudgetStatus: "regular"},
		{ID: uuid.New(), ProjectID: projectID, Code: "COM-CLOSED", ClientName: "Studio", Status: domain.WorkOrderClosed},
		{ID: uuid.New(), ProjectID: projectID, Code: "UNRELATED", ClientName: "Acme", Status: domain.WorkOrderSuspended},
	}}
	h := NewCommercialHandler(service.NewCommercialService(store))
	e := echo.New()

	query := func(filter string) ([]domain.WorkOrder, map[string]int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/work-orders?include_counts=true&client=studio&quick="+filter, nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.Set("workspace", &domain.Workspace{ID: workspaceID})
		require.NoError(t, h.ListWorkOrders(c))
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var result struct {
			Orders []domain.WorkOrder `json:"orders"`
			Counts map[string]int     `json:"counts"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
		return result.Orders, result.Counts
	}
	rows, counts := query("over_budget")
	require.Len(t, rows, 1)
	require.Equal(t, "COM-OVER", rows[0].Code)
	require.Equal(t, map[string]int{"all": 4, "active": 3, "attention": 1, "over_budget": 1, "closed": 1, "suspended": 0}, counts)
	rows, counts = query("active")
	require.Len(t, rows, 3)
	require.Equal(t, "COM-OVER", rows[0].Code)
	require.Equal(t, 4, counts["all"])
}
