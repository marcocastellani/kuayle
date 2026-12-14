package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/stretchr/testify/require"
)

type selectionOrder struct {
	Code         string `json:"code"`
	BudgetStatus string `json:"budget_status"`
	Consumed     *int64 `json:"consumed_minutes"`
	Available    *int64 `json:"available_minutes"`
	ForecastOver int64  `json:"forecast_overrun_minutes"`
	AmountCents  *int64 `json:"amount_cents"`
}

type selectionResult struct {
	Orders []selectionOrder            `json:"orders"`
	Counts domain.WorkOrderQuickCounts `json:"counts"`
}

func (f timeHTTPFixture) selection(t *testing.T, actor uuid.UUID, query string) selectionResult {
	t.Helper()
	var result selectionResult
	require.NoError(t, json.Unmarshal([]byte(f.call(actor, "GET", f.path("work-orders?include_counts=true&"+query), "", 200)), &result))
	return result
}

func selectionCodes(orders []selectionOrder) []string {
	codes := make([]string, len(orders))
	for index, order := range orders {
		codes[index] = order.Code
	}
	return codes
}

// insertOrderWithHours adds a work order and books its minutes directly on
// the ledger, without a card, for the given team.
func (f timeHTTPFixture) insertOrderWithHours(project, client, team uuid.UUID, code, status string, budget *int, minutes int) uuid.UUID {
	order := uuid.New()
	f.db.MustExec(`INSERT INTO commercial_work_orders (id,workspace_id,project_id,client_id,code,description,model,amount_cents,budget_minutes,status)
		VALUES ($1,$2,$3,$4,$5,'Selection','fixed',100000,$6,$7)`, order, f.ws, project, client, code, budget, status)
	if minutes > 0 {
		f.db.MustExec(`INSERT INTO commercial_time_entries (id,workspace_id,project_id,team_id,work_order_id,author_id,worked_on,minutes)
			VALUES ($1,$2,$3,$4,$5,$6,'2026-06-01',$7)`, uuid.New(), f.ws, project, team, order, f.owner, minutes)
	}
	return order
}

func TestWorkOrderQuickFiltersCountAuthorizedOrdersHTTP(t *testing.T) {
	f := newTimeHTTPFixture(t)
	client := uuid.New()
	f.db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$2,'Acme')`, client, f.ws)
	budget := 600
	f.insertOrderWithHours(f.project, client, f.team, "OVER", "active", &budget, 660)
	f.insertOrderWithHours(f.project, client, f.team, "ATTENTION", "active", &budget, 480)
	forecast := f.insertOrderWithHours(f.project, client, f.team, "FORECAST", "active", &budget, 270)
	f.insertOrderWithHours(f.project, client, f.team, "SUSPENDED", "suspended", nil, 60)
	f.insertOrderWithHours(f.project, client, f.team, "CLOSED", "closed", &budget, 0)
	smallBudget := 60
	f.insertOrderWithHours(f.privateProject, client, f.privateTeam, "HIDDEN-OVER", "active", &smallBudget, 120)
	card := f.addCard(f.team, &f.project, 1)
	f.db.MustExec(`UPDATE issue_records SET work_order_id=$2 WHERE id=$1`, card, forecast)
	f.db.MustExec(`INSERT INTO commercial_card_estimates (issue_id,estimate_minutes) VALUES ($1,360)`, card)

	project := "project_id=" + f.project.String()
	all := f.selection(t, f.collaborator, project)
	require.Equal(t, domain.WorkOrderQuickCounts{All: 5, Active: 3, Attention: 1, OverBudget: 1, Suspended: 1, Closed: 1}, all.Counts)
	require.Len(t, all.Orders, 5)
	byCode := map[string]selectionOrder{}
	for _, order := range all.Orders {
		byCode[order.Code] = order
		require.Nil(t, order.AmountCents, "a collaborator never receives amounts")
	}
	require.Equal(t, "over_budget", byCode["OVER"].BudgetStatus)
	require.Equal(t, "attention", byCode["ATTENTION"].BudgetStatus)
	// The forecast overrun is reported apart from actual consumption.
	require.Equal(t, "regular", byCode["FORECAST"].BudgetStatus)
	require.EqualValues(t, 30, byCode["FORECAST"].ForecastOver)
	require.Empty(t, byCode["SUSPENDED"].BudgetStatus, "no thresholds without a budget")
	require.Nil(t, byCode["SUSPENDED"].Available)

	over := f.selection(t, f.collaborator, project+"&quick=over_budget")
	require.Equal(t, []string{"OVER"}, selectionCodes(over.Orders))
	require.Equal(t, all.Counts, over.Counts, "the chosen quick filter does not change the counts")
	active := f.selection(t, f.collaborator, project+"&quick=active")
	require.ElementsMatch(t, []string{"OVER", "ATTENTION", "FORECAST"}, selectionCodes(active.Orders))

	sorted := f.selection(t, f.collaborator, project+"&sort=available")
	require.Equal(t, []string{"OVER", "FORECAST", "ATTENTION", "CLOSED", "SUSPENDED"}, selectionCodes(sorted.Orders))
	hidden := f.selection(t, f.collaborator, project+"&hide_closed=true")
	require.Equal(t, 4, hidden.Counts.All)

	// The private team's order counts only for those who can open its project.
	require.Equal(t, 1, f.selection(t, f.collaborator, "").Counts.OverBudget)
	owned := f.selection(t, f.owner, "")
	require.Equal(t, 6, owned.Counts.All)
	require.Equal(t, 2, owned.Counts.OverBudget)
	require.NotNil(t, owned.Orders[0].AmountCents)

	f.call(f.collaborator, "GET", f.path("work-orders?include_counts=true&project_id="+f.privateProject.String()), "", 404)
	// Across the workspace a guest's list is filtered to nothing; asking for
	// a project directly is refused.
	guest := f.selection(t, f.guest, "")
	require.Empty(t, guest.Orders, "a guest reaches no work order")
	require.Zero(t, guest.Counts.All)
	f.call(f.guest, "GET", f.path("work-orders?include_counts=true&"+project), "", 403)
	f.call(f.owner, "GET", "/api/workspaces/"+f.otherWS.String()+"/commercial/work-orders?include_counts=true&"+project, "", 404)
	f.call(f.owner, "GET", f.path("work-orders?include_counts=true&quick=late"), "", 400)
}

func workbookRows(t *testing.T, body string) [][]string {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader([]byte(body)), int64(len(body)))
	require.NoError(t, err)
	part, err := reader.Open("xl/worksheets/sheet1.xml")
	require.NoError(t, err)
	defer part.Close()
	var sheet struct {
		Rows []struct {
			Cells []struct {
				Text  string `xml:"is>t"`
				Value string `xml:"v"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	require.NoError(t, xml.NewDecoder(part).Decode(&sheet))
	rows := make([][]string, len(sheet.Rows))
	for index, row := range sheet.Rows {
		for _, cell := range row.Cells {
			rows[index] = append(rows[index], cell.Text+cell.Value)
		}
	}
	return rows
}

func TestWorkOrderExportMatchesTheWholeFilteredResultHTTP(t *testing.T) {
	f := newTimeHTTPFixture(t)
	acme, beta := uuid.New(), uuid.New()
	f.db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$3,'Acme Studio'),($2,$3,'Beta')`, acme, beta, f.ws)
	// 100 orders: even numbers belong to Acme, odd to Beta. Those ending in
	// 0 or 5 booked 90 of their 60 budget minutes and are over budget.
	f.db.MustExec(`INSERT INTO commercial_work_orders (id,workspace_id,project_id,client_id,code,description,model,amount_cents,budget_minutes,status)
		SELECT gen_random_uuid(),$1,$2,CASE WHEN i%2=0 THEN $3::uuid ELSE $4::uuid END,'BULK-'||lpad(i::text,3,'0'),'Bulk','fixed',1000*i,60,'active'
		FROM generate_series(1,100) i`, f.ws, f.project, acme, beta)
	f.db.MustExec(`INSERT INTO commercial_time_entries (id,workspace_id,project_id,team_id,work_order_id,author_id,worked_on,minutes)
		SELECT gen_random_uuid(),workspace_id,project_id,$2,id,$3,'2026-06-01',CASE WHEN right(code,1) IN ('0','5') THEN 90 ELSE 30 END
		FROM commercial_work_orders WHERE workspace_id=$1`, f.ws, f.team, f.owner)
	budget := 60
	f.insertOrderWithHours(f.privateProject, acme, f.privateTeam, "HIDDEN", "active", &budget, 90)

	filter := "client=acme&quick=over_budget"
	listed := f.selection(t, f.owner, filter)
	export := func(actor uuid.UUID, query string) [][]string {
		return workbookRows(t, f.call(actor, "GET", f.path("work-orders/export.xlsx?"+query+"&column=amount&column=progress"), "", 200))
	}
	codes := func(rows [][]string) []string {
		var result []string
		for _, row := range rows[1:] {
			result = append(result, row[0])
		}
		return result
	}

	owned := export(f.owner, filter)
	want := []string{"HIDDEN"}
	for i := 10; i <= 100; i += 10 {
		want = append(want, fmt.Sprintf("BULK-%03d", i))
	}
	require.ElementsMatch(t, want, codes(owned), "every authorized match, not one page")
	require.ElementsMatch(t, selectionCodes(listed.Orders), codes(owned), "the file matches the list")
	header := owned[0]
	require.Contains(t, header, "Amount (€)")
	require.Contains(t, header, "Budget hours")
	require.Contains(t, header, "Budget status")
	status, consumption := slices.Index(header, "Budget status"), slices.Index(header, "Consumption (%)")
	for _, row := range owned[1:] {
		require.Equal(t, "Budget exceeded", row[status])
		require.Equal(t, "150", row[consumption], "90 of 60 budget minutes")
	}

	// The list shows 25 orders a page: 51 Acme matches span three pages and
	// the file still holds all of them, in the order of the list.
	wide := f.selection(t, f.owner, "client=acme")
	require.Len(t, wide.Orders, 51)
	require.Equal(t, selectionCodes(wide.Orders), codes(export(f.owner, "client=acme")))

	collaborator := export(f.collaborator, filter)
	require.NotContains(t, codes(collaborator), "HIDDEN")
	require.Len(t, collaborator, 11)
	require.NotContains(t, collaborator[0], "Amount (€)", "requested rates are dropped without access")

	// Rate access is evaluated when exporting, so a revocation applies at once.
	workspaces := repository.NewWorkspaceRepository(f.db)
	ownerCtx := domain.WithAccess(t.Context(), domain.Access{UserID: f.owner, WorkspaceID: f.ws})
	grant := domain.ManagementGrant{UserID: f.collaborator, Profile: "account", ProjectID: &f.project}
	require.NoError(t, workspaces.SetManagementProfile(ownerCtx, f.ws, grant, true))
	require.Contains(t, export(f.collaborator, filter)[0], "Amount (€)")
	require.NoError(t, workspaces.SetManagementProfile(ownerCtx, f.ws, grant, false))
	require.NotContains(t, export(f.collaborator, filter)[0], "Amount (€)")

	require.Len(t, export(f.guest, filter), 1, "a guest's file holds only the header")
	f.call(f.guest, "GET", f.path("work-orders/export.xlsx?project_id="+f.project.String()), "", 403)
	f.call(f.collaborator, "GET", f.path("work-orders/export.xlsx?project_id="+f.privateProject.String()), "", 404)
	f.call(f.owner, "GET", "/api/workspaces/"+f.otherWS.String()+"/commercial/work-orders/export.xlsx?project_id="+f.project.String(), "", 404)
	f.call(f.owner, "GET", f.path("work-orders/export.xlsx?column=margin"), "", 400)
}
