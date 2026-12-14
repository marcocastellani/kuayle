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
	"time"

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

func TestWorkOrderLifecycleHTTP(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sqlx.Connect("pgx", databaseURL)
	require.NoError(t, err)
	defer db.Close()

	owner, pm, member, guest := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	ws, otherWorkspace := uuid.New(), uuid.New()
	for _, actor := range []uuid.UUID{owner, pm, member, guest} {
		db.MustExec(`INSERT INTO users (id,email,name,password_hash) VALUES ($1,$2,'Lifecycle fixture','hash')`, actor, actor.String()+"@example.test")
		defer db.Exec(`DELETE FROM users WHERE id=$1`, actor)
	}
	for _, workspace := range []uuid.UUID{ws, otherWorkspace} {
		db.MustExec(`INSERT INTO workspaces (id,name,slug,owner_id) VALUES ($1,'Lifecycle fixture',$2,$3)`, workspace, workspace.String(), owner)
		defer db.Exec(`DELETE FROM workspaces WHERE id=$1`, workspace)
		for actor, role := range map[uuid.UUID]string{owner: "owner", pm: "member", member: "member", guest: "guest"} {
			db.MustExec(`INSERT INTO workspace_members (workspace_id,user_id,role) VALUES ($1,$2,$3)`, workspace, actor, role)
		}
	}
	team, project, client := uuid.New(), uuid.New(), uuid.New()
	db.MustExec(`INSERT INTO teams (id,workspace_id,name,key,is_private) VALUES ($1,$2,'Private','WOL',true)`, team, ws)
	for _, actor := range []uuid.UUID{pm, member} {
		db.MustExec(`INSERT INTO team_members (team_id,user_id) VALUES ($1,$2)`, team, actor)
	}
	db.MustExec(`INSERT INTO projects (id,workspace_id,name,team_id) VALUES ($1,$2,'Lifecycle project',$3)`, project, ws, team)
	db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$2,'Lifecycle client')`, client, ws)
	workspaces := repository.NewWorkspaceRepository(db)
	ownerContext := domain.WithAccess(t.Context(), domain.Access{UserID: owner, WorkspaceID: ws})
	grant := domain.ManagementGrant{UserID: pm, Profile: "pm", ProjectID: &project}
	require.NoError(t, workspaces.SetManagementProfile(ownerContext, ws, grant, true))
	require.NoError(t, workspaces.SetManagementProfile(ownerContext, ws, domain.ManagementGrant{UserID: owner, Profile: "direction"}, true))

	order, emptyDraft := uuid.New(), uuid.New()
	for index, id := range []uuid.UUID{order, emptyDraft} {
		db.MustExec(`INSERT INTO commercial_work_orders
			(id,workspace_id,project_id,client_id,code,description,model,amount_cents)
			VALUES ($1,$2,$3,$4,$5,'Lifecycle work order','fixed',20000)`, id, ws, project, client, fmt.Sprintf("LIFE-%d", index+1))
	}

	app := &appHandlers{
		workspace:  handler.NewWorkspaceHandler(service.NewWorkspaceService(workspaces, repository.NewUserRepository(db))),
		commercial: handler.NewCommercialHandler(service.NewCommercialService(repository.NewClientRepository(db))),
	}
	const secret = "local-work-order-lifecycle-fixture"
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
	root := "/api/workspaces/" + ws.String() + "/commercial/work-orders/"
	path := root + order.String()
	change := func(actor uuid.UUID, status string, expected int) string {
		return request(actor, http.MethodPatch, path+"/status", fmt.Sprintf(`{"status":%q}`, status), expected)
	}

	active := change(pm, "active", http.StatusOK)
	require.Contains(t, active, `"status":"active"`)
	require.Contains(t, active, `"can_manage_status":true`)
	change(pm, "active", http.StatusOK)
	change(pm, "suspended", http.StatusOK)
	change(pm, "closed", http.StatusOK)
	change(pm, "draft", http.StatusConflict)
	change(pm, "invoiced", http.StatusBadRequest)
	change(member, "active", http.StatusForbidden)
	request(pm, http.MethodDelete, path, "", http.StatusConflict)
	restored := change(pm, "active", http.StatusOK)
	require.Contains(t, restored, `"status":"active"`)
	require.Contains(t, request(member, http.MethodGet, path, "", http.StatusOK), `"can_manage_status":false`)

	var history []struct {
		Previous  string    `json:"previous_status"`
		Status    string    `json:"status"`
		Actor     uuid.UUID `json:"actor_id"`
		ChangedAt time.Time `json:"changed_at"`
	}
	require.NoError(t, json.Unmarshal([]byte(request(member, http.MethodGet, path+"/status-history", "", http.StatusOK)), &history))
	require.Len(t, history, 4)
	require.Equal(t, []string{"draft", "active", "suspended", "closed"},
		[]string{history[0].Previous, history[1].Previous, history[2].Previous, history[3].Previous})
	require.Equal(t, []string{"active", "suspended", "closed", "active"},
		[]string{history[0].Status, history[1].Status, history[2].Status, history[3].Status})
	for _, event := range history {
		require.Equal(t, pm, event.Actor)
		require.False(t, event.ChangedAt.IsZero())
	}

	require.NoError(t, workspaces.SetManagementProfile(ownerContext, ws, grant, false))
	change(pm, "closed", http.StatusForbidden)
	db.MustExec(`DELETE FROM team_members WHERE team_id=$1 AND user_id=$2`, team, member)
	request(member, http.MethodGet, path+"/status-history", "", http.StatusNotFound)
	request(guest, http.MethodGet, path+"/status-history", "", http.StatusNotFound)
	foreign := "/api/workspaces/" + otherWorkspace.String() + "/commercial/work-orders/" + order.String()
	request(owner, http.MethodPatch, foreign+"/status", `{"status":"closed"}`, http.StatusNotFound)
	request(owner, http.MethodGet, foreign+"/status-history", "", http.StatusNotFound)
	request(owner, http.MethodDelete, root+emptyDraft.String(), "", http.StatusNoContent)
	request(owner, http.MethodGet, root+emptyDraft.String(), "", http.StatusNotFound)
}
