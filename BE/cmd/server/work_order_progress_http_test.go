package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestWorkOrderForecastDistinguishesConsumedAndRemainingHours(t *testing.T) {
	f := newTimeHTTPFixture(t)
	order := f.addOrder(f.project, "FORECAST")
	card := f.addCard(f.team, &f.project, 1)
	second := f.addCard(f.team, &f.project, 2)
	f.db.MustExec(`UPDATE issue_records SET work_order_id=$1 WHERE id IN ($2,$3)`, order, card, second)

	orderPath := f.path("work-orders/" + order.String())
	estimate := func(card uuid.UUID) string {
		return f.path("cards/" + card.String() + "/progress")
	}
	f.call(f.owner, "POST", orderPath+"/budget", `{"budget_minutes":6000,"reason":"Baseline"}`, 200)
	f.call(f.collaborator, "PUT", estimate(card), `{"estimate_minutes":1}`, 403)
	f.call(f.owner, "PUT", estimate(card), `{"estimate_minutes":4500}`, 200)
	addTime := func(minutes int) string {
		path := f.path("cards/" + card.String() + "/time-entries")
		entry := fmt.Sprintf(`{"request_id":"%s","worked_on":"2026-06-08","minutes":%d}`, uuid.NewString(), minutes)
		return f.call(f.collaborator, "POST", path, entry, 201)
	}
	addTime(1200)
	addTime(1200)

	assertOrder := func(consumed, planned, available int) {
		t.Helper()
		for _, path := range []string{orderPath, f.path("work-orders?project_id=" + f.project.String())} {
			value := f.call(f.collaborator, "GET", path, "", 200)
			require.Contains(t, value, fmt.Sprintf(`"consumed_minutes":%d`, consumed))
			require.Contains(t, value, fmt.Sprintf(`"planned_minutes":%d`, planned))
			require.Contains(t, value, fmt.Sprintf(`"available_minutes":%d`, available))
			require.NotContains(t, value, `"amount_cents"`)
		}
	}
	assertOrder(2400, 2100, 1500)
	addTime(300)
	assertOrder(2700, 1800, 1500)
	f.call(f.owner, "PUT", estimate(second), `{"estimate_minutes":1800}`, 200)
	assertOrder(2700, 3600, -300)

	value := f.call(f.collaborator, "GET", estimate(card), "", 200)
	require.Contains(t, value, `"estimate_minutes":4500`)
	require.Contains(t, value, `"consumed_minutes":2700`)
	require.Contains(t, value, `"budget_status":"regular"`)
	value = f.call(f.owner, "GET", orderPath, "", 200)
	require.Contains(t, value, `"budget_status":"regular"`)
	require.Contains(t, value, `"forecast_overrun_minutes":300`)

	unbudgeted := f.addOrder(f.project, "UNBUDGETED")
	value = f.call(f.collaborator, "GET", f.path("work-orders/"+unbudgeted.String()), "", 200)
	require.Contains(t, value, `"consumed_minutes":0`)
	require.NotContains(t, value, `"budget_status"`)
	f.call(f.guest, "GET", estimate(card), "", 403)
}

func TestWorkOrderBudgetCrossingKeepsTimeAndNotifiesProjectManager(t *testing.T) {
	f := newTimeHTTPFixture(t)
	order := f.addOrder(f.project, "TIME-LIMIT")
	card := f.addCard(f.team, &f.project, 1)
	f.db.MustExec(`UPDATE issue_records SET work_order_id=$2 WHERE id=$1`, card, order)
	f.db.MustExec(`INSERT INTO management_profiles(workspace_id,user_id,profile,project_id) VALUES ($1,$2,'pm',$3)`, f.ws, f.owner, f.project)
	f.call(f.owner, "POST", f.path("work-orders/"+order.String()+"/budget"),
		`{"budget_minutes":100,"reason":"Budget fixture"}`, 200)

	timePath := f.path("cards/" + card.String() + "/time-entries")
	record := func(minutes int) string {
		body := fmt.Sprintf(`{"request_id":"%s","worked_on":"2026-06-08","minutes":%d}`, uuid.NewString(), minutes)
		return f.call(f.collaborator, "POST", timePath, body, 201)
	}
	cardProgress := f.path("cards/" + card.String() + "/progress")
	record(79)
	require.Contains(t, f.call(f.collaborator, "GET", cardProgress, "", 200), `"order_budget_status":"regular"`)
	record(1)
	require.Contains(t, f.call(f.collaborator, "GET", cardProgress, "", 200), `"order_budget_status":"attention"`)
	record(20)
	require.Contains(t, f.call(f.collaborator, "GET", cardProgress, "", 200), `"order_budget_status":"attention"`)
	require.NotContains(t, f.call(f.owner, "GET", "/api/notifications", "", 200), "work_order_budget_exceeded")
	require.Contains(t, record(1), `"budget_exceeded":true`)
	require.Contains(t, record(1), `"budget_exceeded":true`)
	require.Contains(t, f.call(f.collaborator, "GET", cardProgress, "", 200), `"order_budget_status":"over_budget"`)
	inbox := f.call(f.owner, "GET", "/api/notifications", "", 200)
	require.Equal(t, 1, strings.Count(inbox, "work_order_budget_exceeded"))
	require.Contains(t, inbox, "TIME-LIMIT")
}

// The #18 example: 100 h budget, 40 h worked and 35 h still planned leave 25 h.
// Planning 30 more hours warns the project manager of a 5 h forecast overrun,
// distinct from the 45% actually consumed, once until the plan recovers.
func TestWorkOrderForecastOverrunNotifiesProjectManagerOnce(t *testing.T) {
	f := newTimeHTTPFixture(t)
	order := f.addOrder(f.project, "PLAN-LIMIT")
	card := f.addCard(f.team, &f.project, 1)
	second := f.addCard(f.team, &f.project, 2)
	waiting := f.addCard(f.team, &f.project, 3)
	f.db.MustExec(`UPDATE issue_records SET work_order_id=$1 WHERE id IN ($2,$3)`, order, card, second)
	f.db.MustExec(`INSERT INTO management_profiles(workspace_id,user_id,profile,project_id) VALUES ($1,$2,'pm',$3)`, f.ws, f.owner, f.project)
	f.call(f.owner, "POST", f.path("work-orders/"+order.String()+"/budget"), `{"budget_minutes":6000,"reason":"Baseline"}`, 200)
	estimate := func(card uuid.UUID, minutes int) {
		f.call(f.owner, "PUT", f.path("cards/"+card.String()+"/progress"), fmt.Sprintf(`{"estimate_minutes":%d}`, minutes), 200)
	}
	addTime := func(minutes int) {
		entry := fmt.Sprintf(`{"request_id":"%s","worked_on":"2026-06-08","minutes":%d}`, uuid.NewString(), minutes)
		f.call(f.collaborator, "POST", f.path("cards/"+card.String()+"/time-entries"), entry, 201)
	}
	alerts := func(user uuid.UUID) int {
		return strings.Count(f.call(user, "GET", "/api/notifications", "", 200), "work_order_forecast_overrun")
	}

	estimate(card, 4500)
	addTime(1200)
	addTime(1200)
	addTime(300)
	require.Zero(t, alerts(f.owner))

	estimate(second, 1800)
	inbox := f.call(f.owner, "GET", "/api/notifications", "", 200)
	require.Equal(t, 1, alerts(f.owner))
	require.Contains(t, inbox, "PLAN-LIMIT")
	require.Contains(t, inbox, "by 5 h")
	require.Contains(t, inbox, "45% consumed")
	require.Zero(t, alerts(f.collaborator), "only project managers are notified")

	estimate(second, 2000)
	require.Equal(t, 1, alerts(f.owner), "a plan that stays over budget does not repeat the warning")

	estimate(second, 0)
	f.call(f.owner, "PUT", f.path("cards/"+waiting.String()+"/progress"), `{"estimate_minutes":2400}`, 200)
	f.call(f.owner, "PATCH", f.path("cards/"+waiting.String()+"/work-order"), `{"work_order_id":"`+order.String()+`"}`, 200)
	require.Equal(t, 2, alerts(f.owner), "assigning a planned card can push the order over again")
}
