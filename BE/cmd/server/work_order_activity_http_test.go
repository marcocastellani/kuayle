package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/handler"
	mw "github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/kuayle/kuayle-backend/internal/service"
	jwtpkg "github.com/kuayle/kuayle-backend/pkg/jwt"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
)

func TestWorkOrderActivityAndActualsHTTP(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sqlx.Connect("pgx", url)
	require.NoError(t, err)
	defer db.Close()
	owner, member, guest, ws, foreign := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for name, actor := range map[string]uuid.UUID{"Bea": owner, "Ada": member, "Guest": guest} {
		db.MustExec(`INSERT INTO users (id,email,name,password_hash) VALUES ($1,$2,$3,'hash')`, actor, actor.String()+"@example.test", name)
		defer db.Exec(`DELETE FROM users WHERE id=$1`, actor)
	}
	for _, workspace := range []uuid.UUID{ws, foreign} {
		db.MustExec(`INSERT INTO workspaces (id,name,slug,owner_id) VALUES ($1,'Work',$1::uuid::text,$2)`, workspace, owner)
		defer db.Exec(`DELETE FROM workspaces WHERE id=$1`, workspace)
		for actor, role := range map[uuid.UUID]string{owner: "owner", member: "member", guest: "guest"} {
			db.MustExec(`INSERT INTO workspace_members (workspace_id,user_id,role) VALUES ($1,$2,$3)`, workspace, actor, role)
		}
	}
	open, private, project, client := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	db.MustExec(`INSERT INTO teams (id,workspace_id,name,key,is_private)
		VALUES ($1,$3,'Visible','VIS',false),($2,$3,'Private','PRV',true)`, open, private, ws)
	db.MustExec(`INSERT INTO team_members (team_id,user_id) VALUES ($1,$2)`, private, owner)
	db.MustExec(`INSERT INTO team_statuses (team_id,name,slug,category)
		VALUES ($1,'Todo','todo','unstarted'),($2,'Todo','todo','unstarted')`, open, private)
	db.MustExec(`INSERT INTO projects (id,workspace_id,name) VALUES ($1,$2,'Delivery')`, project, ws)
	db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$2,'Acme')`, client, ws)
	order, otherOrder := uuid.New(), uuid.New()
	db.MustExec(`INSERT INTO commercial_work_orders
		(id,workspace_id,project_id,client_id,code,description,model,amount_cents,status)
		VALUES ($1,$3,$4,$5,'ORD','First','fixed',25000,'active'),
		       ($2,$3,$4,$5,'OTHER','Second','hourly',25000,'active')`, order, otherOrder, ws, project, client)

	openCard, secondCard, secretCard, otherCard := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for index, item := range []struct {
		id, team, order uuid.UUID
		title           string
	}{
		{openCard, open, order, "Public installation"},
		{secondCard, open, order, "Public testing"},
		{secretCard, private, order, "Private tasks"},
		{otherCard, open, otherOrder, "Another order"},
	} {
		var projectID, orderID any = project, item.order
		if item.team == private {
			// A card can move after its time is booked. Its new private scope must
			// hide the original ledger rows from a public-project reader.
			projectID, orderID = nil, nil
		}
		db.MustExec(`INSERT INTO issue_records
			(id,workspace_id,team_id,project_id,work_order_id,number,identifier_text,title,creator_id,status_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,(SELECT id FROM team_statuses WHERE team_id=$3 AND slug='todo'))`, item.id, ws, item.team, projectID, orderID,
			index+1, fmt.Sprintf("TEST-%d", index+1), item.title, owner)
	}
	for _, entry := range []struct {
		team, issue, order, author uuid.UUID
		date                       string
		minutes                    int
	}{
		{open, openCard, order, member, "2026-03-01", 60},
		{open, openCard, order, member, "2026-03-02", 30},
		{open, secondCard, order, owner, "2026-03-02", 90},
		{open, secondCard, order, owner, "2026-02-28", 15},
		{open, otherCard, otherOrder, member, "2026-03-02", 300},
		{private, secretCard, order, owner, "2026-03-02", 400},
		{open, secretCard, order, owner, "2026-03-02", 500},
		{private, openCard, order, owner, "2026-03-02", 600},
	} {
		db.MustExec(`INSERT INTO commercial_time_entries (id,workspace_id,project_id,issue_id,team_id,work_order_id,author_id,worked_on,minutes)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, uuid.New(), ws, project, entry.issue, entry.team, entry.order, entry.author, entry.date, entry.minutes)
	}

	workspaces := repository.NewWorkspaceRepository(db)
	app := &appHandlers{
		workspace:  handler.NewWorkspaceHandler(service.NewWorkspaceService(workspaces, repository.NewUserRepository(db))),
		commercial: handler.NewCommercialHandler(service.NewCommercialService(repository.NewClientRepository(db))),
	}
	const secret = "local-work-order-activity-fixture"
	m := testMiddleware(mw.Auth(secret, repository.NewPersonalAccessTokenRepository(db)))
	m.workspaceMembership = mw.WorkspaceMembership(workspaces, mw.SSONotEnforced)
	e := echo.New()
	registerRoutes(e, app, m)
	server := httptest.NewServer(e)
	defer server.Close()
	get := func(actor uuid.UUID, path string, status int) string {
		t.Helper()
		token, err := jwtpkg.GenerateAccessToken(actor, secret)
		require.NoError(t, err)
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+path, nil)
		require.NoError(t, err)
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		resp, err := server.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, status, resp.StatusCode, "%s: %s", path, body)
		return string(body)
	}

	path := "/api/workspaces/" + ws.String() + "/commercial/work-orders/" + order.String()
	var activities []struct {
		Title  string `json:"title"`
		Status string `json:"status"`
	}
	require.NoError(t, json.Unmarshal([]byte(get(member, path+"/activities", 200)), &activities))
	require.Len(t, activities, 2)
	require.Equal(t, "Public installation", activities[0].Title)
	require.NotEmpty(t, activities[0].Status)
	require.Equal(t, "Public testing", activities[1].Title)
	var actuals struct {
		TotalMinutes int64 `json:"total_minutes"`
		People       []struct {
			Name    string `json:"author_name"`
			Minutes int64  `json:"minutes"`
		} `json:"people"`
	}
	period := "?from=2026-03-01&to=2026-03-31"
	require.NoError(t, json.Unmarshal([]byte(get(member, path+"/actuals"+period, 200)), &actuals))
	require.EqualValues(t, 180, actuals.TotalMinutes)
	require.Len(t, actuals.People, 2)
	require.Equal(t, "Ada", actuals.People[0].Name)
	require.EqualValues(t, 90, actuals.People[0].Minutes)
	require.Equal(t, "Bea", actuals.People[1].Name)
	require.EqualValues(t, 90, actuals.People[1].Minutes)
	require.Contains(t, get(member, path+"/actuals", 200), `"total_minutes":195`)
	require.Contains(t, get(owner, path+"/actuals"+period, 200), `"total_minutes":1680`)
	get(member, path+"/actuals?from=2026-03-31&to=2026-03-01", 400)
	get(guest, path+"/activities", 403)
	get(guest, path+"/actuals"+period, 403)
	foreignPath := "/api/workspaces/" + foreign.String() + "/commercial/work-orders/" + order.String()
	get(member, foreignPath+"/activities", 404)
	get(member, foreignPath+"/actuals"+period, 404)
}
