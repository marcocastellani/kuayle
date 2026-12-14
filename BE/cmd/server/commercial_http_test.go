package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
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
		delegated := uuid.New()
		db.MustExec(`INSERT INTO projects(id,workspace_id,name) VALUES ($1,$2,'Delegated')`, delegated, ws)
		require.NoError(t, workspaces.SetManagementProfile(ctx, ws, domain.ManagementGrant{UserID: member, Profile: "account", ProjectID: &delegated}, true))
		scopedOffer := `{"model":"fixed","amount_cents":45000,"new_offer":{"client_id":"` + client.ID.String() + `","code":"OF-ACCOUNT","accepted_on":"2026-06-01"}}`
		request(member, "POST", projectPath(delegated), scopedOffer, 201)
		require.Contains(t, request(member, "GET", offers+"?project_id="+delegated.String(), "", 200), "OF-ACCOUNT")
		request(member, "GET", offers, "", 403)
		request(member, "POST", projectPath(fixed), scopedOffer, 403)
		unlinkedDocument := offers + "/" + offer.ID.String() + "/documents/order"
		require.Contains(t, request(owner, "PUT", unlinkedDocument, "Not yet scoped", 409), "OFFER_NOT_LINKED")
		request(owner, "GET", unlinkedDocument, "", 404)
		request(owner, "PUT", offers+"/"+uuid.NewString()+"/documents/order", "Unknown offer", 404)
		request(member, "PUT", unlinkedDocument, "No workspace offer grant", 403)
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
		change := `{"request_id":"` + uuid.NewString() + `","approved_on":"2026-06-15","reference":"OF-12B","description":"Extra work","amount_delta_cents":200000,"minutes_delta":900}`
		request(owner, "POST", projectPath(fixed)+"/changes", change, 201)
		request(owner, "POST", projectPath(fixed)+"/changes", change, 201)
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
		require.NoError(t, workspaces.SetManagementProfile(ctx, ws, domain.ManagementGrant{UserID: member, Profile: "pm", ProjectID: &fixed}, true))
		request(member, "GET", documentPath+"?project_id="+fixed.String(), "", 404)
		require.NoError(t, workspaces.SetManagementProfile(ctx, ws, domain.ManagementGrant{UserID: member, Profile: "commercial"}, true))
		require.Equal(t, document, request(member, "GET", documentPath, "", 200))
		// Hold the document row to park the authorized upload after its checks.
		// The membership deletion must wait for that write, then prevent retries.
		blocker, err := db.BeginTxx(t.Context(), nil)
		require.NoError(t, err)
		defer blocker.Rollback()
		_, err = blocker.Exec(`SELECT kind FROM commercial_documents WHERE workspace_id=$1 AND offer_id=$2 AND kind='order' FOR UPDATE`, ws, offer.ID)
		require.NoError(t, err)
		uploadDone := make(chan error, 1)
		go func() {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			part, err := form.CreateFormFile("file", "order.pdf")
			if err != nil {
				uploadDone <- err
				return
			}
			if _, err = io.WriteString(part, document); err != nil {
				uploadDone <- err
				return
			}
			if err = form.Close(); err != nil {
				uploadDone <- err
				return
			}
			token, err := jwtpkg.GenerateAccessToken(member, secret)
			if err != nil {
				uploadDone <- err
				return
			}
			req, err := http.NewRequestWithContext(t.Context(), "PUT", server.URL+documentPath, &body)
			if err != nil {
				uploadDone <- err
				return
			}
			req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
			req.Header.Set("Content-Type", form.FormDataContentType())
			res, err := server.Client().Do(req)
			if err == nil {
				res.Body.Close()
				if res.StatusCode != 204 {
					err = fmt.Errorf("document status %d", res.StatusCode)
				}
			}
			uploadDone <- err
		}()
		waitForBlocked := func(prefix string) bool {
			var blocked bool
			err := db.Get(&blocked, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND query LIKE $1 AND wait_event_type='Lock')`, prefix+"%")
			return err == nil && blocked
		}
		require.Eventually(t, func() bool { return waitForBlocked("INSERT INTO commercial_documents") }, 5*time.Second, 10*time.Millisecond)
		revoked := make(chan error, 1)
		go func() {
			_, err := db.ExecContext(t.Context(), `DELETE FROM team_members WHERE team_id=$1 AND user_id=$2`, hiddenTeam, member)
			revoked <- err
		}()
		require.Eventually(t, func() bool { return waitForBlocked("DELETE FROM team_members") }, 5*time.Second, 10*time.Millisecond)
		require.NoError(t, blocker.Commit())
		require.NoError(t, <-uploadDone)
		require.NoError(t, <-revoked)
		request(member, "GET", projectPath(hourly), "", 404)
		request(member, "GET", documentPath, "", 404)
		request(member, "PUT", documentPath, document, 404)
		require.Equal(t, document, request(owner, "GET", documentPath, "", 200))
		db.MustExec(`DELETE FROM projects WHERE workspace_id=$1 AND id=$2`, ws, hourly)
		request(member, "GET", documentPath, "", 404)
		require.Equal(t, document, request(owner, "GET", documentPath, "", 200))

		{ // Work orders have independent terms and scoped codes.
			require.NoError(t, workspaces.SetManagementProfile(ctx, ws, domain.ManagementGrant{UserID: member, Profile: "commercial"}, false))
			require.NoError(t, workspaces.SetManagementProfile(ctx, ws, domain.ManagementGrant{UserID: member, Profile: "pm", ProjectID: &fixed}, false))
			root := "/api/workspaces/" + ws.String() + "/commercial/work-orders"
			summary := map[string]any{
				"project_id": fixed, "client_id": client.ID, "offer_id": offer.ID,
				"description": "Installation", "model": "fixed", "amount_cents": 24500,
				"starts_on": "2026-07-01", "due_on": "2026-07-15", "budget_minutes": 120,
			}
			input := func() string {
				body, err := json.Marshal(summary)
				require.NoError(t, err)
				return string(body)
			}
			type workOrderResponse struct {
				ID     uuid.UUID `json:"id"`
				Code   string    `json:"code"`
				Status string    `json:"status"`
			}
			request(member, "POST", root, input(), 403)
			var fixedOrder, hourlyOrder workOrderResponse
			first := request(owner, "POST", root, input(), 201)
			require.NoError(t, json.Unmarshal([]byte(first), &fixedOrder))
			require.Regexp(t, `^COM-[0-9]{4}-[0-9]{4,}$`, fixedOrder.Code)
			require.Equal(t, "draft", fixedOrder.Status)
			require.Contains(t, first, `"client_name":"Acme"`)
			summary["code"], summary["description"], summary["model"], summary["amount_cents"] = "CUSTOM-1", "Support", "hourly", 12800
			require.NoError(t, json.Unmarshal([]byte(request(owner, "POST", root, input(), 201)), &hourlyOrder))
			require.NotEqual(t, fixedOrder.ID, hourlyOrder.ID)
			require.Equal(t, "CUSTOM-1", hourlyOrder.Code)
			request(owner, "PATCH", root+"/"+fixedOrder.ID.String(), `{"description":"Updated installation","amount_cents":26000}`, 200)
			require.Contains(t, request(owner, "GET", root+"/"+fixedOrder.ID.String(), "", 200), `"description":"Updated installation"`)
			require.Contains(t, request(owner, "GET", root+"/"+hourlyOrder.ID.String(), "", 200), `"amount_cents":12800`)
			list := request(member, "GET", root+"?project_id="+fixed.String(), "", 200)
			require.Contains(t, list, hourlyOrder.ID.String())
			require.NotContains(t, list, "amount_cents")
			require.NotContains(t, list, "offer_id")
			require.Contains(t, request(member, "GET", root+"/"+fixedOrder.ID.String(), "", 200), `"can_edit":false`)
			request(member, "PATCH", root+"/"+fixedOrder.ID.String(), `{"description":"Denied"}`, 403)
			request(guest, "GET", root+"/"+fixedOrder.ID.String(), "", 403)
			summary["project_id"], summary["code"] = delegated, "custom-1"
			request(owner, "POST", root, input(), 409)
			restrictedTeam, restrictedProject := uuid.New(), uuid.New()
			db.MustExec(`INSERT INTO teams(id,workspace_id,name,key,is_private) VALUES ($1,$2,'Restricted','RST',true)`, restrictedTeam, ws)
			db.MustExec(`INSERT INTO projects(id,workspace_id,name,team_id) VALUES ($1,$2,'Restricted',$3)`, restrictedProject, ws, restrictedTeam)
			summary["project_id"], summary["code"] = restrictedProject, "RESTRICTED"
			var restricted workOrderResponse
			require.NoError(t, json.Unmarshal([]byte(request(owner, "POST", root, input(), 201)), &restricted))
			require.NotContains(t, request(member, "GET", root, "", 200), restricted.ID.String())
			request(member, "GET", root+"/"+restricted.ID.String(), "", 404)
			request(member, "GET", root+"?project_id="+restrictedProject.String(), "", 404)
			otherRoot := "/api/workspaces/" + other.String() + "/commercial/work-orders"
			require.Equal(t, "[]\n", request(member, "GET", otherRoot, "", 200))
			request(member, "GET", otherRoot+"/"+fixedOrder.ID.String(), "", 404)
		}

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
