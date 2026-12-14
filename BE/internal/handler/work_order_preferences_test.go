package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/middleware"
	"github.com/kuayle/kuayle-backend/internal/service"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
)

type workOrderPreferencesStore map[uuid.UUID]domain.UserPreferences

func (s workOrderPreferencesStore) Get(_ context.Context, id uuid.UUID) (*domain.UserPreferences, error) {
	if value, ok := s[id]; ok {
		return &value, nil
	}
	return nil, nil
}

func (s workOrderPreferencesStore) Upsert(_ context.Context, preferences *domain.UserPreferences) error {
	s[preferences.UserID] = *preferences
	return nil
}

func TestWorkOrderListPreferencesArePersonal(t *testing.T) {
	e := echo.New()
	h := NewPreferencesHandler(service.NewPreferencesService(workOrderPreferencesStore{}))
	first, second := uuid.New(), uuid.New()
	req := func(user uuid.UUID, method, jsonBody string, wantStatus int) json.RawMessage {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/api/preferences", strings.NewReader(jsonBody))
		r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		c := e.NewContext(r, w)
		c.Set(string(middleware.UserIDKey), user)
		if method == http.MethodPatch {
			require.NoError(t, h.Update(c))
		} else {
			require.NoError(t, h.Get(c))
		}
		require.Equal(t, wantStatus, w.Code, w.Body.String())
		var response map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		return response["work_order_list"]
	}

	firstBody := `{"work_order_list":{"columns":["amount","due_on"],"sort":"amount_desc","group_by":"client","status":"active","hide_closed":true}}`
	secondBody := `{"work_order_list":{"columns":[],"sort":"code","group_by":"none","q":"retainer"}}`
	req(first, http.MethodPatch, firstBody, 200)
	req(second, http.MethodPatch, secondBody, 200)

	var one, two map[string]any
	require.NoError(t, json.Unmarshal(req(first, http.MethodGet, "", 200), &one))
	require.NoError(t, json.Unmarshal(req(second, http.MethodGet, "", 200), &two))
	require.Equal(t, []any{"amount", "due_on"}, one["columns"])
	require.Equal(t, "amount_desc", one["sort"])
	require.Equal(t, "client", one["group_by"])
	require.Equal(t, "active", one["status"])
	require.Equal(t, true, one["hide_closed"])
	require.Equal(t, []any{}, two["columns"])
	require.Equal(t, "code", two["sort"])
	require.Equal(t, "none", two["group_by"])
	require.Equal(t, "retainer", two["q"])

	req(first, http.MethodPatch, `{"work_order_list":{"columns":["amount","unknown"]}}`, 400)
}
