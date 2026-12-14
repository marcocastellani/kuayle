package main

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/repository"
	"github.com/stretchr/testify/require"
)

func transferBody(t *testing.T, cards []uuid.UUID, destination uuid.UUID, mode string, preview, confirm bool) string {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"card_ids": cards, "destination_id": destination, "mode": mode,
		"preview": preview, "confirm_overrun": confirm, "reason": "Fase successiva",
	})
	require.NoError(t, err)
	return string(payload)
}

func TestWorkOrderTransferPreservesBilledAndPreviouslyRetainedHours(t *testing.T) {
	f := newTimeHTTPFixture(t)
	source := f.addOrder(f.project, "SOURCE")
	destination := f.addOrder(f.project, "DESTINATION")
	final := f.addOrder(f.project, "FINAL")
	third := f.addOrder(f.project, "THIRD")
	card := f.addCard(f.team, &f.project, 1)
	f.db.MustExec(`UPDATE issue_records SET work_order_id=$2 WHERE id=$1`, card, source)
	cardPath := f.path("cards/" + card.String())
	batch := f.path("projects/" + f.project.String() + "/work-order-transfers")
	f.call(f.owner, "PUT", cardPath+"/progress", `{"estimate_minutes":1200}`, 200)
	firstEntry := fmt.Sprintf(`{"request_id":"%s","worked_on":"2026-06-08","minutes":720}`, uuid.NewString())
	f.call(f.collaborator, "POST", cardPath+"/time-entries", firstEntry, 201)
	f.db.MustExec(`UPDATE commercial_time_entries SET billed_minutes=240 WHERE issue_id=$1`, card)
	body := func(target uuid.UUID, mode string, preview, confirm bool) string {
		return transferBody(t, []uuid.UUID{card}, target, mode, preview, confirm)
	}

	f.call(f.collaborator, "POST", batch, body(destination, "unbilled", false, false), 403)
	f.call(f.owner, "POST", batch, body(destination, "", false, false), 400)
	preview := f.call(f.owner, "POST", batch, body(destination, "unbilled", true, false), 200)
	require.Contains(t, preview, "SOURCE")
	require.Contains(t, preview, "DESTINATION")
	require.Contains(t, preview, `"transferred_minutes":480`)
	require.Contains(t, preview, `"retained_minutes":240`)
	require.Contains(t, preview, `"remaining_minutes":480`)
	require.Contains(t, f.call(f.owner, "GET", cardPath+"/work-order", "", 200), "SOURCE")

	f.call(f.owner, "POST", batch, body(destination, "unbilled", false, false), 200)
	require.Contains(t, f.call(f.owner, "GET", cardPath+"/work-order", "", 200), "DESTINATION")
	require.Contains(t, f.call(f.owner, "GET", f.path("work-orders/"+source.String()), "", 200), `"consumed_minutes":240`)
	require.Contains(t, f.call(f.owner, "GET", f.path("work-orders/"+destination.String()), "", 200), `"consumed_minutes":480`)
	require.Contains(t, f.call(f.owner, "GET", cardPath+"/progress", "", 200), `"consumed_minutes":720`)
	// Retrying the original request after its billed part stayed behind is
	// still the same record, not a conflict or a second booking.
	f.call(f.collaborator, "POST", cardPath+"/time-entries", firstEntry, 201)
	require.Contains(t, f.call(f.owner, "GET", cardPath+"/progress", "", 200), `"consumed_minutes":720`)

	f.call(f.owner, "POST", batch, body(final, "remaining", false, false), 200)
	f.call(f.collaborator, "POST", cardPath+"/time-entries",
		fmt.Sprintf(`{"request_id":"%s","worked_on":"2026-06-09","minutes":180}`, uuid.NewString()), 201)
	f.call(f.owner, "POST", batch, body(third, "unbilled", false, false), 200)
	require.Contains(t, f.call(f.owner, "GET", f.path("work-orders/"+destination.String()), "", 200), `"consumed_minutes":480`)
	require.Contains(t, f.call(f.owner, "GET", f.path("work-orders/"+third.String()), "", 200), `"consumed_minutes":180`)
	require.Contains(t, f.call(f.owner, "GET", cardPath+"/progress", "", 200), `"consumed_minutes":900`)
	history := f.call(f.owner, "GET", cardPath+"/work-order-transfers", "", 200)
	require.Contains(t, history, f.owner.String())
	require.Contains(t, history, "Fase successiva")
	require.Contains(t, history, `"mode":"remaining"`)
	require.Contains(t, history, `"mode":"unbilled"`)
	require.Regexp(t, `"changed_at":"\d{4}-\d{2}-\d{2}T`, history)
}

func TestWorkOrderBulkAssignmentRequiresCumulativeConfirmationAndIsAtomic(t *testing.T) {
	f := newTimeHTTPFixture(t)
	order := f.addOrder(f.project, "BULK")
	other := f.addOrder(f.privateProject, "RESTRICTED")
	batch := f.path("projects/" + f.project.String() + "/work-order-transfers")
	f.call(f.owner, "POST", f.path("work-orders/"+order.String()+"/budget"),
		`{"budget_minutes":600,"reason":"Budget fixture"}`, 200)
	cards := make([]uuid.UUID, 15)
	for index := range cards {
		cards[index] = f.addCard(f.team, &f.project, index+1)
		f.call(f.owner, "PUT", f.path("cards/"+cards[index].String()+"/progress"), `{"estimate_minutes":80}`, 200)
	}
	f.call(f.owner, "POST", batch, transferBody(t, cards, other, "remaining", false, false), 404)
	f.call(f.owner, "POST", batch, transferBody(t, []uuid.UUID{cards[0], cards[0]}, order, "remaining", false, false), 400)
	f.call(f.owner, "POST", "/api/workspaces/"+f.otherWS.String()+"/commercial/projects/"+f.project.String()+"/work-order-transfers",
		transferBody(t, cards, order, "remaining", false, false), 404)

	// A project manager cannot reach a card outside the project they manage:
	// the whole batch is refused and no card changes.
	hidden := f.addCard(f.privateTeam, &f.privateProject, 1)
	workspaces := repository.NewWorkspaceRepository(f.db)
	ownerCtx := domain.WithAccess(t.Context(), domain.Access{UserID: f.owner, WorkspaceID: f.ws})
	require.NoError(t, workspaces.SetManagementProfile(ownerCtx, f.ws,
		domain.ManagementGrant{UserID: f.collaborator, Profile: "pm", ProjectID: &f.project}, true))
	f.call(f.collaborator, "POST", batch, transferBody(t, append(cards, hidden), order, "remaining", false, true), 404)

	result := f.call(f.owner, "POST", batch, transferBody(t, cards, order, "remaining", false, false), 409)
	require.Contains(t, result, `"overrun_minutes":600`)
	for _, card := range cards {
		require.Contains(t, f.call(f.owner, "GET", f.path("cards/"+card.String()+"/work-order"), "", 200), `"work_order":null`)
	}
	f.call(f.owner, "POST", batch, transferBody(t, cards, order, "remaining", false, true), 200)
	// The collaborator manages the project: the confirmed overrun reaches them.
	require.Contains(t, f.call(f.collaborator, "GET", "/api/notifications", "", 200), "work_order_forecast_overrun")
	for _, card := range cards {
		path := f.path("cards/" + card.String())
		require.Contains(t, f.call(f.owner, "GET", path+"/work-order", "", 200), "BULK")
		entry := fmt.Sprintf(`{"request_id":"%s","worked_on":"2026-06-09","minutes":10}`, uuid.NewString())
		require.Contains(t, f.call(f.owner, "POST", path+"/time-entries", entry, 201), order.String())
	}
	require.Contains(t, f.call(f.owner, "GET", f.path("work-orders/"+order.String()), "", 200), `"consumed_minutes":150`)
}
