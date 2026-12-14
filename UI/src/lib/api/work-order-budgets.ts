import { api } from './client';

interface BudgetRevision {
	previous_minutes: number | null;
	budget_minutes: number | null;
	reason: string;
	actor_id: string;
	actor_name: string;
	recorded_at: string;
}

export interface WorkOrderBudget {
	original_minutes: number | null;
	budget_minutes: number | null;
	can_edit: boolean;
	revisions: BudgetRevision[];
}

export interface ProjectBudget {
	operating_minutes: number | null;
	commercial_minutes: number;
	uncovered_minutes: number | null;
	can_edit: boolean;
}

const root = (slug: string) => `/api/workspaces/${slug}/commercial`;

export function getWorkOrderBudget(slug: string, order: string) {
	return api.get<WorkOrderBudget>(`${root(slug)}/work-orders/${order}/budget`);
}

export function reviseWorkOrderBudget(slug: string, order: string, budgetMinutes: number | null, reason: string) {
	return api.post<WorkOrderBudget>(`${root(slug)}/work-orders/${order}/budget`, {
		budget_minutes: budgetMinutes,
		reason
	});
}

export function getProjectBudget(slug: string, project: string) {
	return api.get<ProjectBudget>(`${root(slug)}/projects/${project}/budget`);
}

export function setProjectBudget(slug: string, project: string, operatingMinutes: number | null) {
	return api.put<ProjectBudget>(`${root(slug)}/projects/${project}/budget`, { operating_minutes: operatingMinutes });
}
