package main

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// A customer's history spans every project the reader can open. Rows of a
// private team's project and amounts without rate access stay out of it.
func TestClientWorkOrderHistorySpansAccessibleProjectsOnly(t *testing.T) {
	f := newTimeHTTPFixture(t)
	client, other := uuid.New(), uuid.New()
	f.db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$3,'Multi'),($2,$3,'Other')`, client, other, f.ws)
	f.db.MustExec(`INSERT INTO commercial_work_orders (id,workspace_id,project_id,client_id,code,description,model,amount_cents,budget_minutes,status)
		VALUES ($1,$4,$5,$7,'PUBLIC-ORDER','Visible','fixed',100000,600,'active'),
		       ($2,$4,$6,$7,'PRIVATE-ORDER','Restricted','fixed',900000,600,'closed'),
		       ($3,$4,$5,$8,'OTHER-ORDER','Other customer','fixed',5000,NULL,'active')`,
		uuid.New(), uuid.New(), uuid.New(), f.ws, f.project, f.privateProject, client, other)
	history := f.path("work-orders?client_id=" + client.String())

	owned := f.call(f.owner, "GET", history, "", 200)
	require.Contains(t, owned, "PUBLIC-ORDER")
	require.Contains(t, owned, "PRIVATE-ORDER")
	require.NotContains(t, owned, "OTHER-ORDER")
	require.Contains(t, owned, `"amount_cents":900000`)

	seen := f.call(f.collaborator, "GET", history, "", 200)
	require.Contains(t, seen, "PUBLIC-ORDER")
	require.NotContains(t, seen, "PRIVATE-ORDER")
	require.NotContains(t, seen, "OTHER-ORDER")
	require.NotContains(t, seen, "amount_cents")

	f.call(f.owner, "GET", f.path("work-orders?client_id=not-a-client"), "", 400)
	require.Equal(t, "[]\n", f.call(f.owner, "GET",
		"/api/workspaces/"+f.otherWS.String()+"/commercial/work-orders?client_id="+client.String(), "", 200))
}

// The history's value covers hourly orders too: their rate times the hours
// booked so far. Internal orders carry no value, and without rate access no
// order does.
func TestClientWorkOrderHistoryValuesHourlyOrdersByBookedHours(t *testing.T) {
	f := newTimeHTTPFixture(t)
	client := uuid.New()
	f.db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$2,'Hourly')`, client, f.ws)
	fixed, hourly := uuid.New(), uuid.New()
	f.db.MustExec(`INSERT INTO commercial_work_orders (id,workspace_id,project_id,client_id,code,description,model,amount_cents,status)
		VALUES ($1,$3,$4,$5,'FIXED-ORDER','Fixed','fixed',100000,'active'),
		       ($2,$3,$4,$5,'HOURLY-ORDER','Hourly','hourly',6000,'active')`, fixed, hourly, f.ws, f.project, client)
	f.db.MustExec(`INSERT INTO commercial_time_entries (id,workspace_id,project_id,team_id,work_order_id,author_id,worked_on,minutes)
		VALUES ($1,$2,$3,$4,$5,$6,'2026-06-01',90)`, uuid.New(), f.ws, f.project, f.team, hourly, f.owner)
	history := f.path("work-orders?client_id=" + client.String())

	var orders []struct {
		Code  string `json:"code"`
		Value *int64 `json:"value_cents"`
	}
	require.NoError(t, json.Unmarshal([]byte(f.call(f.owner, "GET", history, "", 200)), &orders))
	values := map[string]*int64{}
	for _, order := range orders {
		values[order.Code] = order.Value
	}
	require.NotNil(t, values["FIXED-ORDER"])
	require.EqualValues(t, 100000, *values["FIXED-ORDER"])
	require.NotNil(t, values["HOURLY-ORDER"])
	require.EqualValues(t, 9000, *values["HOURLY-ORDER"], "1.5 h at 60 € an hour")

	require.NotContains(t, f.call(f.collaborator, "GET", history, "", 200), "value_cents")
	// Every work order read carries the value only with rate access.
	for _, path := range []string{"work-orders/" + hourly.String(), "work-orders/" + hourly.String() + "/overview"} {
		require.Contains(t, f.call(f.owner, "GET", f.path(path), "", 200), `"value_cents":9000`)
		require.NotContains(t, f.call(f.collaborator, "GET", f.path(path), "", 200), "value_cents")
	}
}
