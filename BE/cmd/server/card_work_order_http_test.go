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

func TestCardWorkOrderHTTP(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sqlx.Connect("pgx", databaseURL)
	require.NoError(t, err)
	defer db.Close()

	owner, contributor := uuid.New(), uuid.New()
	ws, otherWorkspace := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{owner, contributor} {
		db.MustExec(`INSERT INTO users (id,email,name,password_hash) VALUES ($1,$2,'Card fixture','hash')`, id, id.String()+"@example.test")
		defer db.Exec(`DELETE FROM users WHERE id=$1`, id)
	}
	for _, workspace := range []uuid.UUID{ws, otherWorkspace} {
		db.MustExec(`INSERT INTO workspaces (id,name,slug,owner_id) VALUES ($1,'Card fixture',$2,$3)`, workspace, workspace.String(), owner)
		defer db.Exec(`DELETE FROM workspaces WHERE id=$1`, workspace)
		db.MustExec(`INSERT INTO workspace_members (workspace_id,user_id,role) VALUES ($1,$2,'owner'),($1,$3,'member')`, workspace, owner, contributor)
	}
	team, project, otherProject, client := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	db.MustExec(`INSERT INTO teams (id,workspace_id,name,key,is_private) VALUES ($1,$2,'Private','WOC',true)`, team, ws)
	db.MustExec(`INSERT INTO team_members (team_id,user_id) VALUES ($1,$2),($1,$3)`, team, owner, contributor)
	db.MustExec(`INSERT INTO team_statuses (id,team_id,name,slug,category,is_default) VALUES ($1,$2,'Backlog','backlog','backlog',true)`, uuid.New(), team)
	db.MustExec(`INSERT INTO projects (id,workspace_id,name,team_id) VALUES ($1,$2,'Implementation',$3),($4,$2,'Support',$3)`, project, ws, team, otherProject)
	db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$2,'Card client')`, client, ws)
	active, draft, otherOrder := uuid.New(), uuid.New(), uuid.New()
	db.MustExec(`INSERT INTO commercial_work_orders
		(id,workspace_id,project_id,client_id,code,description,model,amount_cents,status)
		VALUES
		($1,$4,$5,$6,'WORK-A','Implementation','fixed',20000,'active'),
		($2,$4,$5,$6,'WORK-D','Draft','fixed',20000,'draft'),
		($3,$4,$7,$6,'WORK-X','Support','fixed',70000,'active')`, active, draft, otherOrder, ws, project, client, otherProject)

	workspaces := repository.NewWorkspaceRepository(db)
	ownerContext := domain.WithAccess(t.Context(), domain.Access{UserID: owner, WorkspaceID: ws})
	require.NoError(t, workspaces.SetManagementProfile(ownerContext, ws, domain.ManagementGrant{UserID: owner, Profile: "direction"}, true))
	users := repository.NewUserRepository(db)
	projects := repository.NewProjectRepository(db)
	issues := repository.NewIssueRepository(db)
	statuses := repository.NewTeamStatusRepository(db)
	tokens := repository.NewPersonalAccessTokenRepository(db)
	hub := realtime.NewHub(workspaces.RealtimeAccess)
	notifications := service.NewNotificationService(repository.NewNotificationRepository(db))
	issueService := service.NewIssueService(issues, repository.NewTeamRepository(db), statuses, repository.NewIssueHistoryRepository(db), hub, notifications, projects)
	comments := service.NewCommentService(repository.NewCommentRepository(db), issues, hub, notifications)
	app := &appHandlers{
		workspace:  handler.NewWorkspaceHandler(service.NewWorkspaceService(workspaces, users)),
		commercial: handler.NewCommercialHandler(service.NewCommercialService(repository.NewClientRepository(db))),
		issue:      handler.NewIssueHandler(issueService, comments, users, statuses, projects, repository.NewCycleRepository(db), service.NewIssueRelationService(repository.NewIssueRelationRepository(db), issues)),
	}

	const secret = "local-card-work-order-fixture"
	pat, hash, prefix, err := domain.GenerateToken()
	require.NoError(t, err)
	require.NoError(t, tokens.Create(t.Context(), &domain.PersonalAccessToken{
		ID: uuid.New(), UserID: owner, Name: "Card fixture", TokenHash: hash, TokenPrefix: prefix,
		Scopes: pq.StringArray{"issues:read", "issue:create", "issue:update"},
	}))
	middleware := testMiddleware(mw.Auth(secret, tokens))
	middleware.workspaceMembership = mw.WorkspaceMembership(workspaces, mw.SSONotEnforced)
	e := echo.New()
	registerRoutes(e, app, middleware)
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
	associationPath := func(identifier string) string { return root + "/commercial/cards/" + identifier + "/work-order" }
	issueBody := func(title, orderFields string) string {
		return fmt.Sprintf(`{"team_id":%q,"project_id":%q,"title":%q,"description":"Original notes"%s}`, team, project, title, orderFields)
	}
	orderFields := func(id uuid.UUID) string { return fmt.Sprintf(`,"work_order_id":%q`, id) }
	assignment := func(id uuid.UUID) string { return fmt.Sprintf(`{"work_order_id":%q}`, id) }

	type cardResponse struct {
		ID         string `json:"id"`
		Identifier string `json:"identifier"`
	}
	parseCard := func(body string) cardResponse {
		t.Helper()
		var result cardResponse
		require.NoError(t, json.Unmarshal([]byte(body), &result))
		require.NotEmpty(t, result.ID)
		require.NotEmpty(t, result.Identifier)
		return result
	}

	linked := parseCard(request(owner, "POST", root+"/issues", issueBody("Linked card", orderFields(active)), 201))
	link := request(contributor, "GET", associationPath(linked.ID), "", 200)
	require.Contains(t, link, `"code":"WORK-A"`)
	require.NotContains(t, link, "amount_cents")
	require.Contains(t, link, `"can_assign":false`)
	request(uuid.Nil, "GET", associationPath(linked.ID), "", 403)
	request(uuid.Nil, "POST", root+"/issues", issueBody("PAT denied", orderFields(active)), 403)
	request(contributor, "POST", root+"/issues", issueBody("Contributor denied", orderFields(active)), 403)
	request(owner, "POST", root+"/issues", issueBody("Inactive denied", orderFields(draft)), 409)
	request(owner, "POST", root+"/issues", issueBody("Other project denied", orderFields(otherOrder)), 404)
	request(owner, "POST", root+"/issues", issueBody("Multiple denied", `,"work_order_id":["`+active.String()+`","`+draft.String()+`"]`), 400)
	request(owner, "PATCH", associationPath(linked.ID), assignment(draft), 409)

	unassigned := parseCard(request(owner, "POST", root+"/issues", issueBody("Initially unassigned", ""), 201))
	require.Contains(t, request(owner, "GET", associationPath(unassigned.ID), "", 200), `"work_order":null`)
	request(contributor, "PATCH", associationPath(unassigned.ID), assignment(active), 403)
	require.NoError(t, workspaces.SetManagementProfile(ownerContext, ws, domain.ManagementGrant{UserID: contributor, Profile: "pm", ProjectID: &project}, true))
	require.Contains(t, request(contributor, "PATCH", associationPath(unassigned.ID), assignment(active), 200), `"code":"WORK-A"`)

	cardPath := root + "/issues/" + linked.Identifier
	request(owner, "POST", cardPath+"/comments", `{"body":"Original comment"}`, 201)
	request(owner, "PATCH", cardPath, `{"title":"Updated title"}`, 200)
	request(owner, "PATCH", root+"/commercial/work-orders/"+active.String()+"/status", `{"status":"closed"}`, 200)
	card := request(owner, "GET", cardPath, "", 200)
	require.Contains(t, card, `"status":"backlog"`)
	require.Contains(t, card, "Original notes")
	require.NotContains(t, card, active.String())
	require.Contains(t, request(owner, "GET", cardPath+"/comments", "", 200), "Original comment")
	require.Contains(t, request(owner, "GET", cardPath+"/history", "", 200), "Updated title")
	require.Contains(t, request(owner, "GET", associationPath(linked.ID), "", 200), `"status":"closed"`)

	future := parseCard(request(owner, "POST", root+"/issues", issueBody("Future improvement", ""), 201))
	require.Contains(t, request(owner, "GET", associationPath(future.ID), "", 200), `"work_order":null`)
	request(owner, "PATCH", associationPath(future.ID), assignment(active), 409)
	request(owner, "GET", "/api/workspaces/"+otherWorkspace.String()+"/commercial/cards/"+linked.ID+"/work-order", "", 404)

	boardPath := root + "/commercial/cards/work-order-indicators"
	boardBody := fmt.Sprintf(`{"card_ids":[%q,%q,%q]}`, linked.ID, future.ID, uuid.New())
	board := request(contributor, "POST", boardPath, boardBody, 200)
	require.Contains(t, board, linked.ID)
	require.Contains(t, board, `"code":"WORK-A"`)
	require.Contains(t, board, `"status":"closed"`)
	require.Contains(t, board, future.ID)
	require.Contains(t, board, `"work_order":null`)
	require.NotContains(t, board, "amount_cents")
	request(uuid.Nil, "POST", boardPath, boardBody, 403)
	require.JSONEq(t, "[]", request(owner, "POST", "/api/workspaces/"+otherWorkspace.String()+"/commercial/cards/work-order-indicators", boardBody, 200))

	db.MustExec(`DELETE FROM team_members WHERE team_id=$1 AND user_id=$2`, team, contributor)
	require.JSONEq(t, "[]", request(contributor, "POST", boardPath, boardBody, 200))
	request(contributor, "GET", associationPath(linked.ID), "", 404)
	request(contributor, "PATCH", associationPath(future.ID), assignment(active), 404)

	db.MustExec(`DELETE FROM projects WHERE id=$1`, project)
	require.Contains(t, request(owner, "GET", associationPath(linked.ID), "", 200), `"work_order":null`)
	require.Contains(t, request(owner, "GET", cardPath, "", 200), "Original notes")
}
