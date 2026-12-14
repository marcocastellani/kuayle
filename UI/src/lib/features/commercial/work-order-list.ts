import type { WorkOrder, WorkOrderListQuery } from '$lib/api/work-orders';
import { m } from '$lib/features/i18n/messages';

export const workOrderColumns = ['description', 'project', 'model', 'due_on', 'amount', 'available', 'billing', 'progress', 'planned'] as const;
export type WorkOrderColumn = (typeof workOrderColumns)[number];
export type WorkOrderGroupBy = 'none' | 'client';

export const workOrderFilterKeys = ['client', 'q', 'status', 'model', 'from', 'to', 'billing_status', 'hide_closed', 'sort', 'quick'] as const;

export function readWorkOrderFilters(params: Pick<URLSearchParams, 'get'>): WorkOrderListQuery {
	const model = params.get('model');
	const status = params.get('status');
	const sort = params.get('sort');
	const quick = params.get('quick');
	const date = (key: string) => {
		const value = params.get(key);
		return value && /^\d{4}-\d{2}-\d{2}$/.test(value) ? value : undefined;
	};
	const billing = params.get('billing_status');
	return {
		client: params.get('client')?.slice(0, 100),
		q: params.get('q')?.slice(0, 100),
		model: model === 'fixed' || model === 'hourly' || model === 'internal' ? model : undefined,
		status: status === 'active' || status === 'draft' || status === 'suspended' || status === 'closed' ? status : undefined,
		from: date('from'),
		to: date('to'),
		billing_status: billing && /^[a-z_]{1,32}$/.test(billing) ? billing : undefined,
		hide_closed: params.get('hide_closed') === 'true',
		quick: quick === 'active' || quick === 'attention' || quick === 'over_budget' || quick === 'suspended' || quick === 'closed' ? quick : undefined,
		sort: sort === 'amount_desc' || sort === 'due_on' || sort === 'available' ? sort : undefined
	};
}

export function workOrderBillingLabels(value: string) {
	switch (value) {
		case 'not_billed':
		case 'unbilled':
			return m['work_orders.billing_unbilled']();
		case 'partially_billed':
			return m['work_orders.billing_partial']();
		case 'billed':
			return m['work_orders.billing_billed']();
		case 'not_billable':
			return m['work_orders.billing_not_applicable']();
		default:
			return value.replaceAll('_', ' ');
	}
}

export function workOrderTotals(rows: WorkOrder[]) {
	let amount: number | undefined;
	let available: number | undefined;
	for (const order of rows) {
		if (order.model === 'fixed' && order.amount_cents != null) amount = (amount ?? 0) + order.amount_cents;
		if (order.available_minutes != null) available = (available ?? 0) + order.available_minutes;
	}
	return { count: rows.length, amount, available };
}

/** Totals of a customer's history over the rows the API already authorized. */
// The value sums fixed amounts and hourly orders at the hours booked so far.
// Internal orders have no value; any other order without one is unvalued:
// its rates are not readable, and the total says it leaves them out.
export function clientWorkOrderSummary(rows: WorkOrder[]) {
	const { count, available } = workOrderTotals(rows);
	let consumed = 0;
	let value: number | undefined;
	let unvalued = 0;
	const billing = new Map<string, number>();
	for (const order of rows) {
		consumed += order.consumed_minutes ?? 0;
		if (order.value_cents != null) value = (value ?? 0) + order.value_cents;
		// The API also returns internal orders, which the edit type leaves out.
		else if ((order.model as string) !== 'internal') unvalued++;
		if (order.billing_status) billing.set(order.billing_status, (billing.get(order.billing_status) ?? 0) + 1);
	}
	return { count, value, unvalued, consumed, available, billing: [...billing] };
}

interface WorkOrderGroup {
	id: string;
	name: string;
	rows: WorkOrder[];
}

export function groupWorkOrders(rows: WorkOrder[]) {
	const clients = new Map<string, WorkOrderGroup>();
	for (const order of rows) {
		const id = order.client_id || 'internal';
		let group = clients.get(id);
		if (!group) {
			group = { id, name: order.client_name || m['work_orders.internal'](), rows: [] };
			clients.set(id, group);
		}
		group.rows.push(order);
	}
	return clients;
}

export function workOrderColumnLabel(column: WorkOrderColumn) {
	switch (column) {
		case 'description': return m['commercial.description']();
		case 'project': return m['commercial.project']();
		case 'model': return m['commercial.model']();
		case 'due_on': return m['issue.due_date']();
		case 'amount': return m['work_orders.amount']();
		case 'available': return m['work_orders.available']();
		case 'billing': return m['work_orders.billing']();
		case 'progress': return m['work_orders.progress']();
		case 'planned': return m['work_orders.planned']();
	}
}
