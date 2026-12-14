package domain

import "slices"

type PermissionGroup struct {
	Area        string           `json:"area"`
	Permissions []PermissionInfo `json:"permissions"`
}

type PermissionInfo struct {
	Code string `json:"code"`
	Hint string `json:"hint"`
}

// PermissionGroups describes the permission codes shared by roles and PATs.
var PermissionGroups = []PermissionGroup{
	{"issues", []PermissionInfo{
		{PermIssuesRead, "Read visible issues and their history."},
		{PermCommentsRead, "Read discussions on visible issues."},
		{PermIssueCreate, "Create issues, comments and issue templates."},
		{PermIssueUpdate, "Edit issues and change their status."},
		{PermIssueDeleteOwn, "Delete or restore issues you created."},
		{PermIssueDelete, "Moderate comments and extend issue deletion to other authors."},
		{PermTemplatesRead, "Read issue templates."},
		{PermAssetsRead, "Open visible attachments."},
	}},
	{"projects", []PermissionInfo{
		{PermProjectsRead, "Read projects."},
		{PermProjectManage, "Create, edit and delete projects."},
	}},
	{"cycles", []PermissionInfo{
		{PermCyclesRead, "Read cycles and their reports."},
		{PermCycleManage, "Create, edit, complete and delete cycles."},
	}},
	{"labels", []PermissionInfo{
		{PermLabelsRead, "Read labels."},
		{PermLabelManage, "Create, edit and delete labels."},
	}},
	{"views", []PermissionInfo{
		{PermViewsRead, "Read saved views."},
		{PermViewManage, "Create, edit and delete saved views."},
		{PermAnalyticsRead, "Read workspace analytics."},
	}},
	{"wiki", []PermissionInfo{
		{PermWikiRead, "Read visible wiki pages."},
		{PermWikiWrite, "Create, edit and organize wiki pages."},
	}},
	{"members", []PermissionInfo{
		{PermTeamsRead, "Read visible teams and their statuses."},
		{PermTeamManage, "Manage teams, their statuses and membership."},
		{PermMembersRead, "Read member lists."},
		{PermMemberInvite, "Invite people and manage workspace memberships."},
	}},
	{"dev_machines", []PermissionInfo{
		{PermDevMachineRead, "Read available development machines and services."},
		{PermDevMachineCreate, "Create development machines."},
		{PermDevMachineManage, "Operate development machines and launch services."},
		{PermDevMachineAdmin, "Administer workspace machine policies and infrastructure."},
	}},
	{"agents_and_workflows", []PermissionInfo{
		{PermAgentTasksRead, "Read visible agent tasks, history and runs."},
		{PermWorkflowsRead, "Read agent profiles and workflow definitions."},
	}},
	{"settings", []PermissionInfo{
		{PermWorkspacesRead, "Read workspace details."},
		{PermWorkspaceManage, "Manage workspace settings, webhooks and GitHub connections with the same integration controls as the workspace owner."},
		{PermWorkspaceTransfer, "Export a workspace archive including issues, member details and attachments."},
		{PermAccountRead, "Read your account and preferences."},
		{PermAccountWrite, "Change your own account state."},
		{PermNotificationsRead, "Read your notifications."},
		{PermNotificationsWrite, "Update or archive your notifications."},
	}},
}

// Management profiles are interactive only. Keeping these decisions outside
// PermissionGroups excludes them from both custom role templates and PATs.
// "member" is derived from the effective built-in role, never assigned.
var managementProfiles = map[string][]string{
	"work:read":               {"member", "pm", "account", "backoffice", "direction"},
	PermWorkOrderAssign:       {"pm", "account", "direction"},
	PermWorkOrderManageStatus: {"pm", "account", "commercial", "direction"},
	"budget:read":             {"member", "pm", "account", "backoffice", "direction"},
	"budget:write":            {"pm", "direction"},
	"clients:read":            {"member", "pm", "account", "backoffice", "direction"},
	"clients:write":           {"account", "backoffice", "direction"},
	"offers:read":             {"pm", "account", "commercial", "backoffice", "direction"},
	"offers:write":            {"account", "commercial", "backoffice", "direction"},
	"rates:read":              {"pm", "account", "commercial", "backoffice", "direction"},
	"rates:write":             {"account", "commercial", "direction"},
	"costs:read":              {"pm", "account", "direction"},
	"margin:read":             {"pm", "account", "direction"},
	"personnel:read":          {"direction", "personnel"},
	"personnel:manage":        {"personnel"},
	"bonus:write":             {"pm", "account", "direction"},
	"milestones:read":         {"pm", "account", "backoffice", "direction"},
	"milestones:write":        {"pm", "account", "direction"},
	"billing:read":            {"pm", "account", "backoffice", "direction", "send", "confirm"},
	"billing:send":            {"pm", "account", "backoffice", "direction", "send"},
	"billing:confirm":         {"backoffice", "direction", "confirm"},
	"portfolio:read":          {"direction"},
	"timesheets:manage":       {"timesheets"},
}

// ManagementProfiles returns the profiles that can exercise a permission.
// A workspace decision cannot stand in for access to a project's data.
func ManagementProfiles(permission string, project bool) []string {
	if !project {
		switch permission {
		case "clients:read", "clients:write", "offers:read", "offers:write", "rates:read", "rates:write",
			"personnel:read", "personnel:manage", "portfolio:read", "timesheets:manage":
		default:
			return nil
		}
	}
	return slices.Clone(managementProfiles[permission])
}
