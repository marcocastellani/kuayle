import { api } from './client';

export type BudgetConsumptionStatus = 'regular' | 'attention' | 'over_budget';

export interface CardProgress {
	estimate_minutes: number | null;
	consumed_minutes: number;
	budget_status?: BudgetConsumptionStatus;
	order_budget_minutes?: number;
	order_consumed_minutes?: number;
	order_budget_status?: BudgetConsumptionStatus;
	can_plan: boolean;
}

const path = (slug: string, issueId: string) => `/api/workspaces/${slug}/commercial/cards/${issueId}/progress`;

export function getCardProgress(slug: string, issueId: string) {
	return api.get<CardProgress>(path(slug, issueId));
}

export function estimateCard(slug: string, issueId: string, minutes: number | null) {
	return api.put<CardProgress>(path(slug, issueId), { estimate_minutes: minutes });
}
