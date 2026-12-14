import { api } from './client';

export type WorkOrderStatus = 'draft' | 'active' | 'suspended' | 'closed';
export type WorkOrderModel = 'fixed' | 'hourly';

export interface WorkOrderFields {
	client_id: string;
	offer_id?: string | null;
	code: string;
	description: string;
	starts_on: string | null;
	due_on: string | null;
	model: WorkOrderModel;
	amount_cents: number;
	budget_minutes: number | null;
}

export interface WorkOrder extends Omit<WorkOrderFields, 'amount_cents'> {
	id: string;
	project_id: string;
	client_name: string;
	amount_cents?: number;
	available_minutes?: number | null;
	billing_status?: string;
	status: WorkOrderStatus;
	can_edit: boolean;
	can_manage_status: boolean;
}

export function workOrderPath(slug: string, orderId?: string) {
	const path = '/api/workspaces/' + slug + '/commercial/work-orders';
	return orderId ? path + '/' + orderId : path;
}

export type WorkOrderSort = 'code' | 'amount_desc' | 'due_on';

export interface WorkOrderListQuery {
	client?: string;
	q?: string;
	status?: WorkOrderStatus;
	from?: string;
	to?: string;
	model?: WorkOrderModel;
	billing_status?: string;
	hide_closed?: boolean;
	sort?: WorkOrderSort;
}

export function workOrderQueryParams(projectId = '', filters: WorkOrderListQuery = {}) {
	const query = new URLSearchParams();
	if (projectId) query.set('project_id', projectId);
	for (const [key, value] of Object.entries(filters)) {
		if (value === true) query.set(key, 'true');
		else if (typeof value === 'string' && value.trim()) query.set(key, value.trim());
	}
	return query;
}

export function listWorkOrders(slug: string, projectId = '', filters: WorkOrderListQuery = {}) {
	const query = workOrderQueryParams(projectId, filters);
	return api.get<WorkOrder[]>(workOrderPath(slug) + (query.size ? '?' + query : ''));
}

export function getWorkOrder(slug: string, orderId: string) {
	return api.get<WorkOrder>(workOrderPath(slug, orderId));
}

export function createWorkOrder(slug: string, projectId: string, fields: WorkOrderFields) {
	return api.post<WorkOrder>(workOrderPath(slug), { ...fields, project_id: projectId });
}

export function updateWorkOrder(slug: string, orderId: string, fields: Partial<Omit<WorkOrderFields, 'budget_minutes'>>) {
	return api.patch<WorkOrder>(workOrderPath(slug, orderId), fields);
}

export interface WorkOrderStatusChange {
	previous_status: WorkOrderStatus;
	status: WorkOrderStatus;
	actor_id: string;
	actor_name?: string;
	changed_at: string;
}

export function setWorkOrderStatus(slug: string, orderId: string, status: WorkOrderStatus) {
	return api.patch<WorkOrder>(workOrderPath(slug, orderId) + '/status', { status });
}

export function getWorkOrderStatusHistory(slug: string, orderId: string, signal: AbortSignal) {
	return api.get<WorkOrderStatusChange[]>(workOrderPath(slug, orderId) + '/status-history', { signal });
}

export function deleteWorkOrderDraft(slug: string, orderId: string) {
	return api.delete<void>(workOrderPath(slug, orderId));
}
