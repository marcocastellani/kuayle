package main

import (
	"bytes"
	"encoding/json"
	"fmt"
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

func TestWorkOrderOverviewHTTP(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sqlx.Connect("pgx", url)
	require.NoError(t, err)
	defer db.Close()

	owner, pm, guest, ws, foreign := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for name, actor := range map[string]uuid.UUID{"Owner": owner, "Ada Rossi": pm, "Guest": guest} {
		db.MustExec(`INSERT INTO users (id,email,name,password_hash) VALUES ($1,$2,$3,'hash')`, actor, actor.String()+"@example.test", name)
		defer db.Exec(`DELETE FROM users WHERE id=$1`, actor)
	}
	for _, workspace := range []uuid.UUID{ws, foreign} {
		db.MustExec(`INSERT INTO workspaces (id,name,slug,owner_id) VALUES ($1,'Overview',$1::uuid::text,$2)`, workspace, owner)
		defer db.Exec(`DELETE FROM workspaces WHERE id=$1`, workspace)
		for actor, role := range map[uuid.UUID]string{owner: "owner", pm: "member", guest: "guest"} {
			db.MustExec(`INSERT INTO workspace_members (workspace_id,user_id,role) VALUES ($1,$2,$3)`, workspace, actor, role)
		}
	}
	client, offer, project, secretProject, privateTeam := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	db.MustExec(`INSERT INTO commercial_clients (id,workspace_id,name) VALUES ($1,$2,'Acme S.p.A.')`, client, ws)
	db.MustExec(`INSERT INTO commercial_offers (id,workspace_id,client_id,code,accepted_on,purchase_order)
		VALUES($1,$2,$3,'OF-17','2026-03-15','PO-1')`, offer, ws, client)
	db.MustExec(`INSERT INTO teams (id,workspace_id,name,key,is_private) VALUES ($1,$2,'Internal','SEC',true)`, privateTeam, ws)
	db.MustExec(`INSERT INTO projects (id,workspace_id,name,team_id)
		VALUES ($1,$3,'Delivery',NULL),($2,$3,'Restricted',$4)`, project, secretProject, ws, privateTeam)
	workspaces := repository.NewWorkspaceRepository(db)
	ownerContext := domain.WithAccess(t.Context(), domain.Access{UserID: owner, WorkspaceID: ws})
	grant := domain.ManagementGrant{UserID: pm, Profile: "pm", ProjectID: &project}
	require.NoError(t, workspaces.SetManagementProfile(ownerContext, ws, grant, true))
	require.NoError(t, workspaces.SetManagementProfile(ownerContext, ws, domain.ManagementGrant{UserID: owner, Profile: "direction"}, true))

	order, otherOrder := uuid.New(), uuid.New()
	db.MustExec(`INSERT INTO commercial_work_orders
		(id,workspace_id,project_id,client_id,offer_id,code,description,model,amount_cents)
		VALUES($1,$4,$5,$6,$7,'COM-DEL','Delivery order','fixed',42000),
		      ($2,$4,$3,$6,$7,'COM-SEC','Restricted order','fixed',77000)`,
		order, otherOrder, secretProject, ws, project, client, offer)

	app := &appHandlers{
		workspace:  handler.NewWorkspaceHandler(service.NewWorkspaceService(workspaces, repository.NewUserRepository(db))),
		commercial: handler.NewCommercialHandler(service.NewCommercialService(repository.NewClientRepository(db))),
	}
	const secret = "local-work-order-overview-fixture"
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
		var reader io.Reader = strings.NewReader(body)
		contentType := "application/json"
		if (method == http.MethodPost || method == http.MethodPut) && strings.Contains(path, "/documents") {
			var buffer bytes.Buffer
			form := multipart.NewWriter(&buffer)
			file, err := form.CreateFormFile("file", "Commercial terms.txt")
			require.NoError(t, err)
			_, err = io.WriteString(file, body)
			require.NoError(t, err)
			require.NoError(t, form.Close())
			reader, contentType = &buffer, form.FormDataContentType()
		}
		req, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, reader)
		require.NoError(t, err)
		req.Header.Set("Content-Type", contentType)
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		resp, err := server.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, status, resp.StatusCode, "%s %s: %s", method, path, data)
		return string(data)
	}

	commercial := "/api/workspaces/" + ws.String() + "/commercial/"
	path := commercial + "work-orders/" + order.String()
	overview := request(pm, http.MethodGet, path+"/overview", "", http.StatusOK)
	require.Contains(t, overview, `"project_name":"Delivery"`)
	require.Contains(t, overview, `"client_name":"Acme S.p.A."`)
	require.Contains(t, overview, `"name":"Ada Rossi"`)
	require.Contains(t, overview, `"profile":"pm"`)
	require.Contains(t, overview, `"code":"OF-17"`)
	require.Contains(t, overview, `"amount_cents":42000`)
	request(guest, http.MethodGet, path+"/overview", "", http.StatusForbidden)

	request(owner, http.MethodPatch, path, `{"amount_cents":51000}`, http.StatusOK)
	request(owner, http.MethodPatch, path, `{"description":"Description only"}`, http.StatusOK)
	request(owner, http.MethodPatch, commercial+"work-orders/"+otherOrder.String(), `{"amount_cents":88000}`, http.StatusOK)
	var updated struct {
		Changes []struct {
			PreviousCents int64  `json:"previous_amount_cents"`
			AmountCents   int64  `json:"amount_cents"`
			ActorName     string `json:"actor_name"`
		} `json:"changes"`
	}
	require.NoError(t, json.Unmarshal([]byte(request(pm, http.MethodGet, path+"/overview", "", http.StatusOK)), &updated))
	require.Len(t, updated.Changes, 1)
	require.EqualValues(t, 42000, updated.Changes[0].PreviousCents)
	require.EqualValues(t, 51000, updated.Changes[0].AmountCents)
	require.Equal(t, "Owner", updated.Changes[0].ActorName)

	const localNotes = "Delivery work order notes only"
	var attachment struct {
		ID uuid.UUID `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(request(owner, http.MethodPost, path+"/documents", localNotes, http.StatusCreated)), &attachment))
	require.Contains(t, request(pm, http.MethodGet, path+"/overview", "", http.StatusOK), "Commercial terms.txt")
	document := path + "/documents/" + attachment.ID.String()
	require.Equal(t, localNotes, request(pm, http.MethodGet, document, "", http.StatusOK))
	request(owner, http.MethodGet, commercial+"work-orders/"+otherOrder.String()+"/documents/"+attachment.ID.String(), "", http.StatusNotFound)
	request(owner, http.MethodGet, fmt.Sprintf("/api/workspaces/%s/commercial/work-orders/%s/documents/%s", foreign, order, attachment.ID), "", http.StatusNotFound)

	shared := commercial + "offers/" + offer.String() + "/documents/offer?project_id=" + project.String()
	request(owner, http.MethodPut, shared, "File mentioning both projects", http.StatusNoContent)
	request(pm, http.MethodGet, shared, "", http.StatusNotFound)
	request(pm, http.MethodGet, commercial+"work-orders/"+otherOrder.String()+"/overview", "", http.StatusNotFound)
	require.NotContains(t, request(pm, http.MethodGet, path+"/overview", "", http.StatusOK), `"shared_documents":["offer"]`)

	require.NoError(t, workspaces.SetManagementProfile(ownerContext, ws, grant, false))
	redacted := request(pm, http.MethodGet, path+"/overview", "", http.StatusOK)
	require.Contains(t, redacted, "Description only")
	for _, forbidden := range []string{"amount_cents", "OF-17", "51000", "Commercial terms.txt"} {
		require.NotContains(t, redacted, forbidden)
	}
	request(pm, http.MethodGet, document, "", http.StatusForbidden)
	request(pm, http.MethodPost, path+"/documents", "Denied attachment", http.StatusForbidden)
}
