package main

import (
	"encoding/json"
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

func TestProjectAndWorkOrderBudgetsHTTP(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sqlx.Connect("pgx", databaseURL)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	director, pm, member, guest := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	workspace, otherWorkspace := uuid.New(), uuid.New()
	project, privateProject, privateTeam := uuid.New(), uuid.New(), uuid.New()

	for _, user := range []uuid.UUID{director, pm, member, guest} {
		db.MustExec(`INSERT INTO users (id,email,name,password_hash) VALUES ($1,$2,'Test','hash')`, user, user.String()+"@example.test")
		t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id=$1`, user) })
	}
	for _, ws := range []uuid.UUID{workspace, otherWorkspace} {
		db.MustExec(`INSERT INTO workspaces (id,name,slug,owner_id) VALUES ($1,'Test',$1::uuid::text,$2)`, ws, director)
		t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM workspaces WHERE id=$1`, ws) })
		for user, role := range map[uuid.UUID]string{director: "owner", pm: "member", member: "member", guest: "guest"} {
			db.MustExec(`INSERT INTO workspace_members (workspace_id,user_id,role) VALUES ($1,$2,$3)`, ws, user, role)
		}
	}
	db.MustExec(`INSERT INTO teams (id,workspace_id,name,key,is_private) VALUES ($1,$2,'Private','PRV',true)`, privateTeam, workspace)
	db.MustExec(`INSERT INTO projects (id,workspace_id,name,team_id) VALUES ($1,$3,'Public',NULL),($2,$3,'Private',$4)`, project, privateProject, workspace, privateTeam)

	wsRepo := repository.NewWorkspaceRepository(db)
	ownerCtx := domain.WithAccess(t.Context(), domain.Access{UserID: director, WorkspaceID: workspace})
	require.NoError(t, wsRepo.SetManagementProfile(ownerCtx, workspace, domain.ManagementGrant{UserID: director, Profile: "direction"}, true))
	pmGrant := domain.ManagementGrant{UserID: pm, Profile: "pm", ProjectID: &project}
	require.NoError(t, wsRepo.SetManagementProfile(ownerCtx, workspace, pmGrant, true))

	users := repository.NewUserRepository(db)
	clientRepo := repository.NewClientRepository(db)
	h := &appHandlers{
		workspace:  handler.NewWorkspaceHandler(service.NewWorkspaceService(wsRepo, users)),
		clients:    handler.NewClientHandler(service.NewClientService(clientRepo)),
		commercial: handler.NewCommercialHandler(service.NewCommercialService(clientRepo)),
	}
	const secret = "commercial-budget-fixture"
	m := testMiddleware(mw.Auth(secret, repository.NewPersonalAccessTokenRepository(db)))
	m.workspaceMembership = mw.WorkspaceMembership(wsRepo, mw.SSONotEnforced)
	e := echo.New()
	registerRoutes(e, h, m)
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)

	call := func(actor uuid.UUID, method, path, body string, status int) string {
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
	scope := "/api/workspaces/" + workspace.String()
	workOrders := scope + "/commercial/work-orders"
	projectBudget := func(projectID uuid.UUID) string {
		return scope + "/commercial/projects/" + projectID.String() + "/budget"
	}

	// The operating plan can be entered before any work order covers it.
	summary := call(pm, "PUT", projectBudget(project), `{"operating_minutes":9600}`, 200)
	require.Contains(t, summary, `"operating_minutes":9600`)
	require.Contains(t, summary, `"commercial_minutes":0`)
	require.Contains(t, summary, `"uncovered_minutes":9600`)
	call(member, "PUT", projectBudget(project), `{"operating_minutes":400}`, 403)
	call(guest, "GET", projectBudget(project), "", 403)
	call(pm, "GET", projectBudget(privateProject), "", 404)

	var client struct {
		ID uuid.UUID `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(call(director, "POST", scope+"/clients", `{"name":"Cliente budget"}`, 201)), &client))
	createOrder := func(model, budget string) uuid.UUID {
		t.Helper()
		body := fmt.Sprintf(`{"project_id":"%s","client_id":"%s","description":"Ordine","model":"%s","amount_cents":10000,"budget_minutes":%s}`, project, client.ID, model, budget)
		var created struct {
			ID uuid.UUID `json:"id"`
		}
		require.NoError(t, json.Unmarshal([]byte(call(director, "POST", workOrders, body, 201)), &created))
		require.NotEqual(t, uuid.Nil, created.ID)
		return created.ID
	}
	fixed := createOrder("fixed", "4800")
	hourly := createOrder("hourly", "null")
	fixedBudget := workOrders + "/" + fixed.String() + "/budget"
	hourlyBudget := workOrders + "/" + hourly.String() + "/budget"
	require.Contains(t, call(member, "GET", hourlyBudget, "", 200), `"original_minutes":null`)
	call(pm, "POST", fixedBudget, `{"budget_minutes":6000}`, 400)
	first := call(pm, "POST", fixedBudget, `{"budget_minutes":6000,"reason":"Nuova attività"}`, 200)
	require.Contains(t, first, `"original_minutes":4800`)
	require.Contains(t, first, `"budget_minutes":6000`)
	require.Contains(t, first, pm.String())
	require.Contains(t, first, "Nuova attività")
	require.Regexp(t, `"recorded_at":"\d{4}-\d{2}-\d{2}T`, first)

	second := call(pm, "POST", fixedBudget, `{"budget_minutes":5400,"reason":"Riduzione del perimetro"}`, 200)
	require.Contains(t, second, `"original_minutes":4800`)
	require.Contains(t, second, `"budget_minutes":5400`)
	require.Contains(t, second, "Nuova attività")
	require.Contains(t, second, "Riduzione del perimetro")
	require.Contains(t, call(pm, "POST", hourlyBudget, `{"budget_minutes":600,"reason":"Primo budget"}`, 200), `"original_minutes":600`)
	call(director, "PATCH", workOrders+"/"+fixed.String(), `{"budget_minutes":5}`, 400)
	call(director, "DELETE", workOrders+"/"+fixed.String(), "", 409)

	summary = call(member, "GET", projectBudget(project), "", 200)
	require.Contains(t, summary, `"operating_minutes":9600`)
	require.Contains(t, summary, `"commercial_minutes":6000`)
	require.Contains(t, summary, `"uncovered_minutes":3600`)
	require.NotContains(t, summary, "amount_cents")
	call(director, "GET", "/api/workspaces/"+otherWorkspace.String()+"/commercial/work-orders/"+fixed.String()+"/budget", "", 404)
	require.NoError(t, wsRepo.SetManagementProfile(ownerCtx, workspace, pmGrant, false))
	call(pm, "POST", fixedBudget, `{"budget_minutes":1,"reason":"Revocato"}`, 403)
}
