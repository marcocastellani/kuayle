package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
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
	h := &appHandlers{workspace: handler.NewWorkspaceHandler(service.NewWorkspaceService(workspaces, users)), clients: handler.NewClientHandler(service.NewClientService(repository.NewClientRepository(db))), commercial: handler.NewCommercialHandler(service.NewCommercialService(repository.NewClientRepository(db)))}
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
		var reader io.Reader = strings.NewReader(body)
		contentType := "application/json"
		if method == "PUT" && strings.Contains(path, "/documents/") {
			var buffer bytes.Buffer
			form := multipart.NewWriter(&buffer)
			part, err := form.CreateFormFile("file", "order.pdf")
			require.NoError(t, err)
			_, err = io.WriteString(part, body)
			require.NoError(t, err)
			require.NoError(t, form.Close())
			reader = &buffer
			contentType = form.FormDataContentType()
		}
		req, err := http.NewRequest(method, server.URL+path, reader)
		require.NoError(t, err)
		req.Header.Set("Content-Type", contentType)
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
	created := request(owner, "POST", base, `{"name":"Acme"}`, http.StatusCreated)
	var client domain.Client
	require.NoError(t, json.Unmarshal([]byte(created), &client))
	{
		ctx := domain.WithAccess(t.Context(), domain.Access{UserID: owner, WorkspaceID: ws})
		require.NoError(t, workspaces.SetManagementProfile(ctx, ws, domain.ManagementGrant{UserID: owner, Profile: "commercial"}, true))
		directory := base + "/" + client.ID.String()
		var division, contact struct {
			ID uuid.UUID `json:"id"`
		}
		require.NoError(t, json.Unmarshal([]byte(request(owner, "POST", directory+"/divisions", `{"name":"Quality","description":"Quality management"}`, 201)), &division))
		require.NoError(t, json.Unmarshal([]byte(request(owner, "POST", directory+"/contacts", `{"first_name":"Ada","last_name":"Rossi","division_id":"`+division.ID.String()+`","email":"ada@example.test"}`, 201)), &contact))
		require.Contains(t, request(member, "GET", directory+"/contacts", "", 200), "ada@example.test")
		require.Contains(t, request(member, "GET", directory+"/divisions", "", 200), "Quality")
		request(member, "POST", directory+"/contacts", `{"first_name":"No","last_name":"Write"}`, 403)

		offers := "/api/workspaces/" + ws.String() + "/commercial/offers"
		offerBody := request(owner, "POST", offers, `{"client_id":"`+client.ID.String()+`","code":"OF-12","accepted_on":"2026-06-01","purchase_order":"PO-1"}`, 201)
		var offer struct {
			ID uuid.UUID `json:"id"`
		}
		require.NoError(t, json.Unmarshal([]byte(offerBody), &offer))
		require.NotEqual(t, uuid.Nil, offer.ID)
		request(member, "GET", offers, "", 403)
		fixed, hourly, hiddenTeam := uuid.New(), uuid.New(), uuid.New()
		db.MustExec(`INSERT INTO teams(id,workspace_id,name,key,is_private) VALUES ($1,$2,'Private','HID',true)`, hiddenTeam, ws)
		db.MustExec(`INSERT INTO team_members(team_id,user_id) VALUES ($1,$2)`, hiddenTeam, member)
		db.MustExec(`INSERT INTO projects(id,workspace_id,name,team_id) VALUES ($1,$3,'Fixed',NULL),($2,$3,'Hourly',$4)`, fixed, hourly, ws, hiddenTeam)
		projectPath := func(id uuid.UUID) string {
			return "/api/workspaces/" + ws.String() + "/commercial/projects/" + id.String()
		}
		for _, x := range []struct {
			id     uuid.UUID
			model  string
			amount string
		}{{fixed, "fixed", "1000000"}, {hourly, "hourly", "10000"}} {
			created := request(owner, "POST", projectPath(x.id), `{"offer_id":"`+offer.ID.String()+`","model":"`+x.model+`","amount_cents":`+x.amount+`,"budget_minutes":6000,"division_id":"`+division.ID.String()+`","primary_contact_id":"`+contact.ID.String()+`"}`, 201)
			require.Contains(t, created, offer.ID.String())
			require.Contains(t, created, contact.ID.String())
			require.Contains(t, created, `"model":"`+x.model+`"`)
		}
		request(owner, "POST", projectPath(fixed)+"/changes", `{"approved_on":"2026-06-15","reference":"OF-12B","description":"Extra work","amount_delta_cents":200000,"minutes_delta":900}`, 201)
		got := request(owner, "GET", projectPath(fixed), "", 200)
		require.Contains(t, got, `"amount_cents":1000000`)
		require.Contains(t, got, `"current_amount_cents":1200000`)
		require.Contains(t, got, `"current_budget_minutes":6900`)
		require.Contains(t, got, `"reference":"OF-12B"`)
		require.Contains(t, request(owner, "GET", projectPath(hourly), "", 200), `"current_amount_cents":10000`)
		documentPath := offers + "/" + offer.ID.String() + "/documents/order"
		const document = "%PDF-1.7\nFictional order\n%%EOF"
		request(owner, "PUT", documentPath, document, 204)
		require.Equal(t, document, request(owner, "GET", documentPath, "", 200))
		request(member, "GET", documentPath, "", 403)
		require.NoError(t, workspaces.SetManagementProfile(ctx, ws, domain.ManagementGrant{UserID: member, Profile: "commercial"}, true))
		require.Equal(t, document, request(member, "GET", documentPath, "", 200))
		db.MustExec(`DELETE FROM team_members WHERE team_id=$1 AND user_id=$2`, hiddenTeam, member)
		request(member, "GET", projectPath(hourly), "", 404)
		request(member, "GET", documentPath, "", 404)
		request(member, "PUT", documentPath, document, 404)
		require.Equal(t, document, request(owner, "GET", documentPath, "", 200))

	}

	path := base + "/" + client.ID.String()
	request(member, "PUT", path, `{"name":"Changed","active":false}`, http.StatusForbidden)
	request(owner, "PUT", path, `{"name":"  Acme S.p.A.  ","active":false,"code":"AC"}`, http.StatusOK)
	require.Contains(t, request(member, "GET", base, "", http.StatusOK), `"name":"Acme S.p.A."`)
	require.Contains(t, request(member, "GET", base, "", http.StatusOK), `"active":false`)
	request(owner, "PUT", path, `{"name":" "}`, http.StatusBadRequest)
	request(owner, "PUT", "/api/workspaces/"+other.String()+"/clients/"+client.ID.String(), `{"name":"Wrong workspace"}`, http.StatusForbidden)
	require.Contains(t, request(member, "GET", base, "", http.StatusOK), "Acme")
	request(member, "POST", base, `{"name":"No"}`, http.StatusForbidden)
	request(guest, "GET", base, "", http.StatusForbidden)
	require.NotContains(t, request(member, "GET", "/api/workspaces/"+other.String()+"/clients", "", http.StatusOK), "Acme")
}
