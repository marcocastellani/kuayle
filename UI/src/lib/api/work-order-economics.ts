import { api } from './client';
import { workOrderPath } from './work-orders';

export type WorkOrderBillingStatus = 'unbilled' | 'partially_billed' | 'billed' | 'not_billable';
export type EditableBillingStatus = Exclude<WorkOrderBillingStatus, 'not_billable'>;

export interface WorkOrderEconomics {
	budget_minutes: number | null;
	revenue_cents?: number;
	cost_cents?: number;
	margin_cents?: number;
	billing_status?: WorkOrderBillingStatus;
	billed_minutes?: number;
	can_read_costs: boolean;
	can_edit_cost: boolean;
	can_confirm_billing: boolean;
}

export function getWorkOrderEconomics(slug: string, order: string) {
	return api.get<WorkOrderEconomics>(workOrderPath(slug, order) + '/economics');
}

export function updateWorkOrderEconomics(
	slug: string,
	order: string,
	change: { cost_cents: number | null } | { billing_status: EditableBillingStatus; billed_minutes?: number }
) {
	return api.patch<WorkOrderEconomics>(workOrderPath(slug, order) + '/economics', change);
}
