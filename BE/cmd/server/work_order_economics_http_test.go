package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/handler"
	mw "github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/kuayle/kuayle-backend/internal/service"
	jwtpkg "github.com/kuayle/kuayle-backend/pkg/jwt"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
)

func TestWorkOrderEconomicsHTTP(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sqlx.Connect("pgx", url)
	require.NoError(t, err)
	defer db.Close()
	owner, contributor, billingOnly, workspace, foreign := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, actor := range []uuid.UUID{owner, contributor, billingOnly} {
		db.MustExec(`INSERT INTO users (id,email,name,password_hash) VALUES ($1,$2,'Economics','hash')`, actor, actor.String()+"@example.test")
		defer db.Exec(`DELETE FROM users WHERE id=$1`, actor)
	}
	for _, ws := range []uuid.UUID{workspace, foreign} {
		db.MustExec(`INSERT INTO workspaces (id,name,slug,owner_id) VALUES ($1,'Economics',$1::uuid::text,$2)`, ws, owner)
		defer db.Exec(`DELETE FROM workspaces WHERE id=$1`, ws)
		for actor, role := range map[uuid.UUID]string{owner: "owner", contributor: "member", billingOnly: "member"} {
			db.MustExec(`INSERT INTO workspace_members (workspace_id,user_id,role) VALUES ($1,$2,$3)`, ws, actor, role)
		}
	}
	team, private, client, project, privateProject := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	db.MustExec(`INSERT INTO teams (id,workspace_id,name,key,is_private)
		VALUES ($1,$3,'Visible','ECO',false),($2,$3,'Private','PEC',true)`, team, private, workspace)
	db.MustExec(`INSERT INTO team_members (team_id,user_id) VALUES ($1,$2)`, private, owner)
	db.MustExec(`INSERT INTO projects (id,workspace_id,name,team_id)
		VALUES ($1,$3,'Delivery',NULL),($2,$3,'Private',$4)`, project, privateProject, workspace, private)
	db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$2,'Example')`, client, workspace)
	fixed, hourly, hidden := uuid.New(), uuid.New(), uuid.New()
	db.MustExec(`INSERT INTO commercial_work_orders
		(id,workspace_id,project_id,client_id,code,description,model,amount_cents,budget_minutes,status)
		VALUES ($1,$4,$5,$7,'FIXED','Fixed','fixed',100000,600,'active'),
		       ($2,$4,$5,$7,'HOURLY','Hourly','hourly',12000,600,'active'),
		       ($3,$4,$6,$7,'PRIVATE','Private','fixed',900000,600,'active')`,
		fixed, hourly, hidden, workspace, project, privateProject, client)
	db.MustExec(`INSERT INTO commercial_time_entries (id,workspace_id,project_id,team_id,work_order_id,author_id,worked_on,minutes)
		VALUES ($1,$3,$4,$5,$6,$8,'2026-03-19',90),
		       ($2,$3,$4,$5,$7,$8,'2026-03-19',300)`, uuid.New(), uuid.New(), workspace, project, team, hourly, fixed, owner)
	workspaces := repository.NewWorkspaceRepository(db)
	ownerContext := domain.WithAccess(t.Context(), domain.Access{UserID: owner, WorkspaceID: workspace})
	require.NoError(t, workspaces.SetManagementProfile(ownerContext, workspace, domain.ManagementGrant{UserID: owner, Profile: "direction"}, true))
	require.NoError(t, workspaces.SetManagementProfile(ownerContext, workspace, domain.ManagementGrant{UserID: billingOnly, Profile: "confirm"}, true))

	app := &appHandlers{
		workspace:  handler.NewWorkspaceHandler(service.NewWorkspaceService(workspaces, repository.NewUserRepository(db))),
		commercial: handler.NewCommercialHandler(service.NewCommercialService(repository.NewClientRepository(db))),
	}
	const secret = "local-work-order-economics-fixture"
	m := testMiddleware(mw.Auth(secret, repository.NewPersonalAccessTokenRepository(db)))
	m.workspaceMembership = mw.WorkspaceMembership(workspaces, mw.SSONotEnforced)
	e := echo.New()
	registerRoutes(e, app, m)
	server := httptest.NewServer(e)
	defer server.Close()
	request := func(actor uuid.UUID, method, path, body string, status int) string {
		t.Helper()
		token, err := jwtpkg.GenerateAccessToken(actor, secret)
		require.NoError(t, err)
		req, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, strings.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		resp, err := server.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, status, resp.StatusCode, "%s %s: %s", method, path, data)
		return string(data)
	}
	economics := func(ws, order uuid.UUID) string {
		return fmt.Sprintf("/api/workspaces/%s/commercial/work-orders/%s/economics", ws, order)
	}
	fixedPath, hourlyPath := economics(workspace, fixed), economics(workspace, hourly)
	initial := request(owner, http.MethodGet, fixedPath, "", http.StatusOK)
	require.Contains(t, initial, `"revenue_cents":100000`)
	require.NotContains(t, initial, "margin_cents")
	require.NotContains(t, initial, "cost_cents")
	updated := request(owner, http.MethodPatch, fixedPath, `{"cost_cents":63000,"billing_status":"partially_billed","billed_minutes":120}`, http.StatusOK)
	for _, field := range []string{`"budget_minutes":600`, `"revenue_cents":100000`, `"cost_cents":63000`, `"margin_cents":37000`, `"billed_minutes":120`, `"billing_status":"partially_billed"`} {
		require.Contains(t, updated, field)
	}
	hourlyView := request(owner, http.MethodGet, hourlyPath, "", http.StatusOK)
	require.Contains(t, hourlyView, `"revenue_cents":18000`)
	require.NotContains(t, hourlyView, "63000")
	request(contributor, http.MethodGet, fixedPath, "", http.StatusForbidden)
	request(billingOnly, http.MethodPatch, fixedPath, `{"cost_cents":0,"billing_status":"billed"}`, http.StatusForbidden)
	billing := request(billingOnly, http.MethodGet, fixedPath, "", http.StatusOK)
	require.Contains(t, billing, `"billing_status":"partially_billed"`)
	for _, field := range []string{"revenue_cents", "cost_cents", "margin_cents"} {
		require.NotContains(t, billing, field)
	}
	full := request(billingOnly, http.MethodPatch, fixedPath, `{"billing_status":"billed"}`, http.StatusOK)
	require.Contains(t, full, `"billed_minutes":300`)
	request(billingOnly, http.MethodPatch, fixedPath, `{"billing_status":"unbilled"}`, http.StatusConflict)
	db.MustExec(`INSERT INTO commercial_time_entries (id,workspace_id,project_id,team_id,work_order_id,author_id,worked_on,minutes)
		VALUES ($1,$2,$3,$4,$5,$6,'2026-03-19',60)`, uuid.New(), workspace, project, private, hourly, owner)
	request(billingOnly, http.MethodPatch, hourlyPath, `{"billing_status":"billed"}`, http.StatusForbidden)
	require.NoError(t, workspaces.SetManagementProfile(ownerContext, workspace, domain.ManagementGrant{UserID: contributor, Profile: "commercial"}, true))
	hourlyView = request(contributor, http.MethodGet, hourlyPath, "", http.StatusOK)
	require.Contains(t, hourlyView, `"revenue_cents":18000`)
	request(billingOnly, http.MethodGet, economics(workspace, hidden), "", http.StatusNotFound)
	request(owner, http.MethodGet, economics(foreign, fixed), "", http.StatusNotFound)
	request(owner, http.MethodPatch, fixedPath, `{"cost_cents":-1}`, http.StatusBadRequest)
	request(owner, http.MethodPatch, fixedPath, `{"billing_status":"ready"}`, http.StatusBadRequest)
	cleared := request(owner, http.MethodPatch, fixedPath, `{"cost_cents":null}`, http.StatusOK)
	require.NotContains(t, cleared, "margin_cents")
	require.Contains(t, cleared, `"billing_status":"billed"`)
}
