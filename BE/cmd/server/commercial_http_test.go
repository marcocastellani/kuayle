package main

import (
	"context"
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

func TestCommercialClientsHTTP(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sqlx.Connect("pgx", url)
	require.NoError(t, err)
	defer db.Close()
	owner, member, guest, ws, other := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{owner, member, guest} {
		db.MustExec(`INSERT INTO users(id,email,name,password_hash) VALUES($1,$2,'Test','hash')`, id, id.String()+"@example.test")
		defer db.Exec(`DELETE FROM users WHERE id=$1`, id)
	}
	for _, id := range []uuid.UUID{ws, other} {
		db.MustExec(`INSERT INTO workspaces(id,name,slug,owner_id) VALUES($1,'Test',$2,$3)`, id, id.String(), owner)
		defer db.Exec(`DELETE FROM workspaces WHERE id=$1`, id)
		for user, role := range map[uuid.UUID]string{owner: "owner", member: "member", guest: "guest"} {
			db.MustExec(`INSERT INTO workspace_members(workspace_id,user_id,role) VALUES($1,$2,$3)`, id, user, role)
		}
	}
	workspaces := repository.NewWorkspaceRepository(db)
	require.NoError(t, workspaces.SetManagementProfile(domain.WithAccess(context.Background(), domain.Access{UserID: owner, WorkspaceID: ws}), ws, domain.ManagementGrant{UserID: owner, Profile: "backoffice"}, true))
	users := repository.NewUserRepository(db)
	tokens := repository.NewPersonalAccessTokenRepository(db)
	h := &appHandlers{workspace: handler.NewWorkspaceHandler(service.NewWorkspaceService(workspaces, users)), clients: handler.NewClientHandler(service.NewClientService(repository.NewClientRepository(db)))}
	secret := "commercial-http-test-secret"
	m := testMiddleware(mw.Auth(secret, tokens))
	m.workspaceMembership = mw.WorkspaceMembership(workspaces, mw.SSONotEnforced)
	e := echo.New()
	registerRoutes(e, h, m)
	server := httptest.NewServer(e)
	defer server.Close()
	request := func(actor uuid.UUID, method, path, body string, status int) string {
		t.Helper()
		token, err := jwtpkg.GenerateAccessToken(actor, secret)
		require.NoError(t, err)
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		resp, err := server.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, status, resp.StatusCode, "%s", data)
		return string(data)
	}
	base := "/api/workspaces/" + ws.String() + "/clients"
	request(owner, "POST", base, `{"name":"Acme"}`, http.StatusCreated)
	require.Contains(t, request(member, "GET", base, "", http.StatusOK), "Acme")
	request(member, "POST", base, `{"name":"No"}`, http.StatusForbidden)
	request(guest, "GET", base, "", http.StatusForbidden)
	require.NotContains(t, request(member, "GET", "/api/workspaces/"+other.String()+"/clients", "", http.StatusOK), "Acme")
}
