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
	"github.com/kuayle/kuayle-backend/internal/realtime"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/kuayle/kuayle-backend/internal/service"
	jwtpkg "github.com/kuayle/kuayle-backend/pkg/jwt"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
)

type timeHTTPFixture struct {
	db                         *sqlx.DB
	owner, collaborator, guest uuid.UUID
	ws, otherWS                uuid.UUID
	project, privateProject    uuid.UUID
	team, privateTeam          uuid.UUID
	call                       func(uuid.UUID, string, string, string, int) string
}

func newTimeHTTPFixture(t *testing.T) timeHTTPFixture {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sqlx.Connect("pgx", databaseURL)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	f := timeHTTPFixture{
		db: db, owner: uuid.New(), collaborator: uuid.New(), guest: uuid.New(),
		ws: uuid.New(), otherWS: uuid.New(), project: uuid.New(), privateProject: uuid.New(),
		team: uuid.New(), privateTeam: uuid.New(),
	}
	for _, user := range []uuid.UUID{f.owner, f.collaborator, f.guest} {
		db.MustExec(`INSERT INTO users (id,email,name,password_hash) VALUES ($1,$2,'Test','hash')`, user, user.String()+"@example.test")
		t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id=$1`, user) })
	}
	for _, ws := range []uuid.UUID{f.ws, f.otherWS} {
		db.MustExec(`INSERT INTO workspaces (id,name,slug,owner_id) VALUES ($1,'Test',$1::uuid::text,$2)`, ws, f.owner)
		t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM workspaces WHERE id=$1`, ws) })
		for user, role := range map[uuid.UUID]string{f.owner: "owner", f.collaborator: "member", f.guest: "guest"} {
			db.MustExec(`INSERT INTO workspace_members (workspace_id,user_id,role) VALUES ($1,$2,$3)`, ws, user, role)
		}
	}
	db.MustExec(`INSERT INTO teams (id,workspace_id,name,key,is_private) VALUES ($1,$3,'Delivery','DEL',false),($2,$3,'Restricted','RES',true)`, f.team, f.privateTeam, f.ws)
	db.MustExec(`INSERT INTO team_statuses (team_id,name,slug,category) VALUES ($1,'Todo','todo','unstarted'),($2,'Todo','todo','unstarted')`, f.team, f.privateTeam)
	db.MustExec(`INSERT INTO team_members (team_id,user_id) VALUES ($1,$2)`, f.privateTeam, f.owner)
	db.MustExec(`INSERT INTO projects (id,workspace_id,name,team_id) VALUES ($1,$3,'Delivery',$4),($2,$3,'Restricted',$5)`, f.project, f.privateProject, f.ws, f.team, f.privateTeam)

	workspaceRepo := repository.NewWorkspaceRepository(db)
	ownerCtx := domain.WithAccess(t.Context(), domain.Access{UserID: f.owner, WorkspaceID: f.ws})
	require.NoError(t, workspaceRepo.SetManagementProfile(ownerCtx, f.ws, domain.ManagementGrant{UserID: f.owner, Profile: "direction"}, true))
	clientRepo := repository.NewClientRepository(db)
	users := repository.NewUserRepository(db)
	projects := repository.NewProjectRepository(db)
	issues := repository.NewIssueRepository(db)
	statuses := repository.NewTeamStatusRepository(db)
	notifications := service.NewNotificationService(repository.NewNotificationRepository(db))
	hub := realtime.NewHub(workspaceRepo.RealtimeAccess)
	issueService := service.NewIssueService(issues, repository.NewTeamRepository(db), statuses, repository.NewIssueHistoryRepository(db), hub, notifications, projects)
	comments := service.NewCommentService(repository.NewCommentRepository(db), issues, hub, notifications)
	h := &appHandlers{
		issue: handler.NewIssueHandler(issueService, comments, users, statuses, projects, repository.NewCycleRepository(db),
			service.NewIssueRelationService(repository.NewIssueRelationRepository(db), issues)),
		workspace:  handler.NewWorkspaceHandler(service.NewWorkspaceService(workspaceRepo, users)),
		clients:    handler.NewClientHandler(service.NewClientService(clientRepo)),
		commercial: handler.NewCommercialHandler(service.NewCommercialService(clientRepo)),
		notif:      handler.NewNotificationHandler(notifications),
	}
	const secret = "card-time-test-fixture"
	m := testMiddleware(mw.Auth(secret, repository.NewPersonalAccessTokenRepository(db)))
	m.workspaceMembership = mw.WorkspaceMembership(workspaceRepo, mw.SSONotEnforced)
	e := echo.New()
	registerRoutes(e, h, m)
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)

	f.call = func(actor uuid.UUID, method, path, body string, status int) string {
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
	return f
}

func (f timeHTTPFixture) addCard(team uuid.UUID, project *uuid.UUID, number int) uuid.UUID {
	id := uuid.New()
	f.db.MustExec(`INSERT INTO issues (id,workspace_id,team_id,project_id,number,identifier_text,title,creator_id,status_id)
		VALUES($1,$2,$3,$4,$5,$6,'Test card',$7,(SELECT id FROM team_statuses WHERE team_id=$3 LIMIT 1))`,
		id, f.ws, team, project, number, "TEST-"+id.String(), f.owner)
	return id
}

func (f timeHTTPFixture) addOrder(project uuid.UUID, code string) uuid.UUID {
	client, order := uuid.New(), uuid.New()
	f.db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES($1,$2,'Cliente')`, client, f.ws)
	f.db.MustExec(`INSERT INTO commercial_work_orders (id,workspace_id,project_id,client_id,code,description,model,amount_cents,status)
		VALUES($1,$2,$3,$4,$5,'Test','hourly',12000,'active')`, order, f.ws, project, client, code)
	return order
}

func (f timeHTTPFixture) path(resource string) string {
	return "/api/workspaces/" + f.ws.String() + "/commercial/" + resource
}

func TestCardTimeFollowsActiveWorkOrderHTTP(t *testing.T) {
	f := newTimeHTTPFixture(t)
	card := f.addCard(f.team, &f.project, 1)
	privateCard := f.addCard(f.privateTeam, nil, 2)
	privateProjectCard := f.addCard(f.privateTeam, &f.privateProject, 3)
	cardPath := func(card uuid.UUID) string {
		return f.path("cards/" + card.String() + "/time-entries")
	}
	entry := func(request uuid.UUID, minutes int) string {
		return fmt.Sprintf(`{"request_id":"%s","worked_on":"2026-06-08","minutes":%d,"note":"Verifica"}`, request, minutes)
	}
	payload := entry(uuid.New(), 90)

	require.Contains(t, f.call(f.collaborator, "POST", cardPath(card), payload, 409), "WORK_ORDER_INACTIVE")
	f.call(f.collaborator, "POST", cardPath(privateCard), payload, 404)
	f.call(f.collaborator, "POST", cardPath(privateProjectCard), payload, 404)
	f.call(f.collaborator, "POST", "/api/workspaces/"+f.otherWS.String()+"/commercial/cards/"+card.String()+"/time-entries", payload, 404)

	order := f.addOrder(f.project, "TIME-01")
	other := f.addOrder(f.project, "TIME-02")
	f.db.MustExec(`UPDATE issue_records SET work_order_id=$2 WHERE id=$1`, card, order)
	f.call(f.guest, "POST", cardPath(card), payload, 403)
	attempt := strings.TrimSuffix(payload, "}") + `,"work_order_id":"` + other.String() + `"}`
	f.call(f.collaborator, "POST", cardPath(card), attempt, 400)
	first := f.call(f.collaborator, "POST", cardPath(card), payload, 201)
	require.Contains(t, first, order.String())
	require.Contains(t, first, `"minutes":90`)
	require.NotContains(t, first, "cents")
	require.JSONEq(t, first, f.call(f.collaborator, "POST", cardPath(card), payload, 201))

	orderStatus := f.path("work-orders/" + order.String() + "/status")
	f.call(f.owner, "PATCH", orderStatus, `{"status":"suspended"}`, 200)
	require.Contains(t, f.call(f.collaborator, "POST", cardPath(card), entry(uuid.New(), 30), 409), "WORK_ORDER_INACTIVE")
	f.call(f.owner, "PATCH", orderStatus, `{"status":"closed"}`, 200)
	require.Contains(t, f.call(f.collaborator, "POST", cardPath(card), entry(uuid.New(), 30), 409), "WORK_ORDER_INACTIVE")
	require.JSONEq(t, "["+first+"]", f.call(f.collaborator, "GET", cardPath(card), "", 200))
	f.call(f.owner, "PATCH", orderStatus, `{"status":"active"}`, 200)
	f.call(f.collaborator, "POST", cardPath(card), entry(uuid.New(), 30), 201)
	require.Contains(t, f.call(f.collaborator, "GET", cardPath(card), "", 200), `"minutes":30`)
	require.NotContains(t, f.call(f.owner, "GET", cardPath(card), "", 200), `"minutes":90`)
}
