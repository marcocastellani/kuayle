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
	"github.com/kuayle/kuayle-backend/internal/realtime"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/kuayle/kuayle-backend/internal/service"
	jwtpkg "github.com/kuayle/kuayle-backend/pkg/jwt"
	"github.com/labstack/echo/v5"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestInternalWorkOrderHTTP(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sqlx.Connect("pgx", databaseURL)
	require.NoError(t, err)
	defer db.Close()
	owner, contributor, ws, another := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, user := range []uuid.UUID{owner, contributor} {
		db.MustExec(`INSERT INTO users (id,email,name,password_hash) VALUES ($1,$2,'Internal order fixture','hash')`, user, user.String()+"@example.test")
		defer db.Exec(`DELETE FROM users WHERE id=$1`, user)
	}
	for _, workspace := range []uuid.UUID{ws, another} {
		db.MustExec(`INSERT INTO workspaces (id,name,slug,owner_id) VALUES ($1,'Internal order fixture',$2,$3)`, workspace, workspace.String(), owner)
		defer db.Exec(`DELETE FROM workspaces WHERE id=$1`, workspace)
		db.MustExec(`INSERT INTO workspace_members (workspace_id,user_id,role) VALUES ($1,$2,'owner'),($1,$3,'member')`, workspace, owner, contributor)
	}
	team := uuid.New()
	db.MustExec(`INSERT INTO teams (id,workspace_id,name,key,is_private) VALUES ($1,$2,'Private','INT',true)`, team, ws)
	db.MustExec(`INSERT INTO team_members (team_id,user_id) VALUES ($1,$2),($1,$3)`, team, owner, contributor)
	db.MustExec(`INSERT INTO team_statuses (id,team_id,name,slug,category,is_default) VALUES ($1,$2,'Backlog','backlog','backlog',true)`, uuid.New(), team)
	client := uuid.New()
	db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$2,'External client')`, client, ws)
	workspaces := repository.NewWorkspaceRepository(db)
	require.NoError(t, workspaces.SetManagementProfile(domain.WithAccess(t.Context(), domain.Access{UserID: owner, WorkspaceID: ws}),
		ws, domain.ManagementGrant{UserID: owner, Profile: "direction"}, true))
	users := repository.NewUserRepository(db)
	projects := repository.NewProjectRepository(db)
	issues := repository.NewIssueRepository(db)
	statuses := repository.NewTeamStatusRepository(db)
	tokens := repository.NewPersonalAccessTokenRepository(db)
	issueService := service.NewIssueService(issues, repository.NewTeamRepository(db), statuses, repository.NewIssueHistoryRepository(db), realtime.NewHub(workspaces.RealtimeAccess), nil, projects)
	handlers := &appHandlers{
		workspace:  handler.NewWorkspaceHandler(service.NewWorkspaceService(workspaces, users)),
		project:    handler.NewProjectHandler(service.NewProjectService(projects)),
		commercial: handler.NewCommercialHandler(service.NewCommercialService(repository.NewClientRepository(db))),
		issue:      handler.NewIssueHandler(issueService, nil, users, statuses, projects, repository.NewCycleRepository(db), service.NewIssueRelationService(repository.NewIssueRelationRepository(db), issues)),
	}

	const secret = "local-internal-order-fixture"
	pat, hash, prefix, err := domain.GenerateToken()
	require.NoError(t, err)
	require.NoError(t, tokens.Create(t.Context(), &domain.PersonalAccessToken{
		ID: uuid.New(), UserID: owner, Name: "Internal order fixture", TokenHash: hash, TokenPrefix: prefix,
		Scopes: pq.StringArray{"project:manage", "issues:read", "issue:create"},
	}))
	middleware := testMiddleware(mw.Auth(secret, tokens))
	middleware.workspaceMembership = mw.WorkspaceMembership(workspaces, mw.SSONotEnforced)
	e := echo.New()
	registerRoutes(e, handlers, middleware)
	server := httptest.NewServer(e)
	defer server.Close()

	request := func(actor uuid.UUID, method, path, body string, status int) string {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, strings.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		if actor == uuid.Nil {
			req.Header.Set("Authorization", "Bearer "+pat)
		} else {
			token, err := jwtpkg.GenerateAccessToken(actor, secret)
			require.NoError(t, err)
			req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		}
		resp, err := server.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, status, resp.StatusCode, "%s %s: %s", method, path, data)
		return string(data)
	}
	root := "/api/workspaces/" + ws.String()
	projectBody := fmt.Sprintf(`{"name":"Internal maintenance","team_id":%q,"is_internal":true}`, team)
	createdProject := request(owner, "POST", root+"/projects", projectBody, 201)
	require.Contains(t, createdProject, `"is_internal":true`)
	var project struct {
		ID uuid.UUID `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(createdProject), &project))
	request(uuid.Nil, "POST", root+"/projects", projectBody, 403)

	createCard := func(title string, projectID *uuid.UUID) (uuid.UUID, string) {
		t.Helper()
		body, err := json.Marshal(map[string]any{"title": title, "team_id": team, "project_id": projectID})
		require.NoError(t, err)
		var card struct {
			ID         uuid.UUID `json:"id"`
			Identifier string    `json:"identifier"`
		}
		require.NoError(t, json.Unmarshal([]byte(request(contributor, "POST", root+"/issues", string(body), 201)), &card))
		return card.ID, card.Identifier
	}
	card, _ := createCard("Internal task", &project.ID)
	moved, movedKey := createCard("Moved into internal project", nil)
	request(contributor, "PATCH", root+"/issues/"+movedKey, fmt.Sprintf(`{"project_id":%q}`, project.ID), 200)

	var link struct {
		WorkOrder struct {
			ID uuid.UUID `json:"id"`
		} `json:"work_order"`
	}
	path := root + "/commercial/cards/" + card.String() + "/work-order"
	require.NoError(t, json.Unmarshal([]byte(request(contributor, "GET", path, "", 200)), &link))
	require.NotEqual(t, uuid.Nil, link.WorkOrder.ID)
	require.Contains(t, request(contributor, "GET", root+"/commercial/cards/"+moved.String()+"/work-order", "", 200), link.WorkOrder.ID.String())

	orderPath := root + "/commercial/work-orders/" + link.WorkOrder.ID.String()
	order := request(owner, "GET", orderPath, "", 200)
	require.Contains(t, order, `"model":"internal"`)
	require.Contains(t, order, `"status":"active"`)
	require.NotContains(t, order, `"offer_id"`)
	require.NotContains(t, order, `"amount_cents"`)
	require.NotContains(t, order, `"client_id"`)
	require.Contains(t, order, `"can_manage_status":false`)
	request(owner, "PATCH", orderPath+"/status", `{"status":"closed"}`, 409)
	request(owner, "POST", root+"/commercial/work-orders",
		fmt.Sprintf(`{"project_id":%q,"client_id":%q,"model":"fixed","amount_cents":100,"description":"Forbidden terms"}`, project.ID, client), 409)
	request(owner, "POST", root+"/commercial/projects/"+project.ID.String(),
		fmt.Sprintf(`{"offer_id":%q,"model":"fixed","amount_cents":100}`, uuid.New()), 409)
	request(owner, "GET", root+"/commercial/projects/"+project.ID.String(), "", 404)

	timePath := root + "/commercial/cards/" + card.String() + "/time-entries"
	entry := request(contributor, "POST", timePath,
		fmt.Sprintf(`{"request_id":%q,"worked_on":"2026-06-02","minutes":45,"note":"Internal maintenance"}`, uuid.New()), 201)
	require.Contains(t, entry, link.WorkOrder.ID.String())
	require.Contains(t, entry, `"minutes":45`)
	require.NotContains(t, entry, "bill")
	request(owner, "GET", "/api/workspaces/"+another.String()+"/commercial/cards/"+card.String()+"/work-order", "", 404)
	db.MustExec(`DELETE FROM team_members WHERE team_id=$1 AND user_id=$2`, team, contributor)
	request(contributor, "GET", path, "", 404)
	request(contributor, "GET", timePath, "", 404)
}
