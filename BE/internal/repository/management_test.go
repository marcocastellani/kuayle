package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestManagementAccess(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db := isolatedPrivacyDatabase(t, url)
	repo := NewWorkspaceRepository(db)
	ws, other, public, private, a, b := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	owner, admin, guest, pm, hours, costs := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	roles := map[uuid.UUID]string{owner: "owner", admin: "admin", guest: "guest", pm: "member", hours: "member", costs: "member"}
	for id := range roles {
		db.MustExec(`INSERT INTO users(id,email,name,password_hash) VALUES ($1,$2,'Control','dummy')`, id, id.String()+"@test.invalid")
	}
	for _, id := range []uuid.UUID{ws, other} {
		db.MustExec(`INSERT INTO workspaces(id,name,slug,owner_id) VALUES ($1,'Control',$2,$3)`, id, id.String(), owner)
		for user, role := range roles {
			db.MustExec(`INSERT INTO workspace_members(workspace_id,user_id,role) VALUES($1,$2,$3)`, id, user, role)
		}
	}
	db.MustExec(`INSERT INTO teams(id,workspace_id,name,key,is_private) VALUES ($1,$3,'Public','PUB',false),($2,$3,'Private','PRI',true)`, public, private, ws)
	db.MustExec(`INSERT INTO projects(id,workspace_id,team_id,name) VALUES ($1,$5,$3,'A'),($2,$5,$4,'B')`, a, b, public, private, ws)
	ctx := func(user uuid.UUID) context.Context {
		return domain.WithAccess(t.Context(), domain.Access{UserID: user, WorkspaceID: ws})
	}
	assign := func(user uuid.UUID, profile string, project *uuid.UUID) error {
		return repo.SetManagementProfile(ctx(owner), ws, domain.ManagementGrant{UserID: user, Profile: profile, ProjectID: project}, true)
	}
	require.ErrorIs(t, assign(guest, "direction", nil), ErrRoleGrant)
	require.NoError(t, assign(hours, "timesheets", nil))
	require.NoError(t, assign(costs, "personnel", nil))
	require.NoError(t, assign(pm, "pm", &a))
	check := func(actor context.Context, workspace, project uuid.UUID, permission string, want bool) {
		t.Helper()
		got, err := repo.ManagementAllows(actor, workspace, project, permission)
		require.NoError(t, err)
		require.Equal(t, want, got, permission)
	}
	check(ctx(guest), ws, a, "work:read", false)
	check(ctx(admin), ws, a, "costs:read", false)
	check(ctx(hours), ws, uuid.Nil, "timesheets:manage", true)
	check(ctx(hours), ws, uuid.Nil, "personnel:manage", false)
	check(ctx(costs), ws, uuid.Nil, "personnel:manage", true)
	check(ctx(costs), ws, uuid.Nil, "timesheets:manage", false)
	check(ctx(pm), ws, a, "budget:write", true)
	check(ctx(pm), ws, a, "billing:send", true)
	check(ctx(pm), ws, a, "billing:confirm", false)
	check(ctx(pm), ws, b, "work:read", false)
	db.MustExec(`INSERT INTO team_members(team_id,user_id) VALUES ($1,$2)`, private, pm)
	check(ctx(pm), ws, b, "work:read", true)
	check(ctx(pm), ws, b, "budget:write", false)
	check(ctx(pm), other, a, "budget:write", false)
	check(domain.WithAccess(t.Context(), domain.Access{UserID: pm, WorkspaceID: other}), other, a, "work:read", false)
	check(domain.PublicContext(ctx(pm)), ws, a, "work:read", false)
	check(domain.WithAccess(t.Context(), domain.Access{UserID: pm, WorkspaceID: ws, TokenScopes: domain.TokenScopes()}), ws, a, "budget:write", false)
	beforeOverride, err := repo.ManagementHistory(ctx(owner), ws)
	require.NoError(t, err)
	require.NoError(t, repo.SetTeamRole(ctx(owner), ws, pm, public, "guest"))
	check(ctx(pm), ws, a, "budget:write", false)
	check(ctx(pm), ws, b, "work:read", true)
	custom := uuid.NewString()
	db.MustExec(`INSERT INTO workspace_roles(workspace_id,key,name,permissions) VALUES($1,$2,'Reader',ARRAY['projects:read','issues:read'])`, ws, custom)
	require.NoError(t, repo.SetTeamRole(ctx(owner), ws, pm, public, custom))
	check(ctx(pm), ws, a, "budget:write", true)
	check(ctx(pm), ws, a, "budget:read", true)
	check(ctx(pm), ws, a, "clients:read", true)
	check(ctx(pm), ws, a, "work:read", true)
	require.NoError(t, repo.SetTeamRole(ctx(owner), ws, pm, public, ""))
	afterOverride, err := repo.ManagementHistory(ctx(owner), ws)
	require.NoError(t, err)
	require.Len(t, afterOverride, len(beforeOverride)+3)
	events := afterOverride[len(beforeOverride):]
	require.Equal(t, &public, events[0].TeamID)
	require.Equal(t, "guest", *events[0].NextRole)
	require.Equal(t, &owner, events[1].ActorID)
	require.Equal(t, &custom, events[2].PreviousRole)
	require.Nil(t, events[2].NextRole)
	require.NoError(t, assign(hours, "send", nil))
	check(ctx(hours), ws, a, "billing:send", true)
	check(ctx(hours), ws, a, "billing:confirm", false)
	require.NoError(t, assign(costs, "confirm", nil))
	check(ctx(costs), ws, a, "billing:send", false)
	check(ctx(costs), ws, a, "billing:confirm", true)
	t.Run("concurrent revocations record a single change", func(t *testing.T) {
		before, err := repo.ManagementHistory(ctx(owner), ws)
		require.NoError(t, err)
		deadline, cancel := context.WithTimeout(ctx(owner), 5*time.Second)
		defer cancel()
		results := make(chan error, 2)
		for range 2 {
			go func() {
				results <- repo.SetManagementProfile(deadline, ws, domain.ManagementGrant{UserID: hours, Profile: "send"}, false)
			}()
		}
		for range 2 {
			require.NoError(t, <-results)
		}
		after, err := repo.ManagementHistory(ctx(owner), ws)
		require.NoError(t, err)
		require.Len(t, after, len(before)+1)
		check(ctx(hours), ws, a, "billing:send", false)
	})
	t.Run("demotion records the actor and prevents revival", func(t *testing.T) {
		_, err := repo.UpdateMemberRole(ctx(owner), ws, hours, "guest")
		require.NoError(t, err)
		_, err = repo.UpdateMemberRole(ctx(owner), ws, hours, "member")
		require.NoError(t, err)
		check(ctx(hours), ws, uuid.Nil, "timesheets:manage", false)
		history, err := repo.ManagementHistory(ctx(owner), ws)
		require.NoError(t, err)
		last := history[len(history)-1]
		require.NotNil(t, last.Granted)
		require.False(t, *last.Granted)
		require.Equal(t, "timesheets", *last.Profile)
		require.Equal(t, &owner, last.ActorID)
	})
}
