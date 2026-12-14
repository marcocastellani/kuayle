package main

import (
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
