import { api } from './client';
import { listWorkOrders, type WorkOrderStatus } from './work-orders';

interface WorkOrderReference {
	id: string;
	code: string;
	client_id?: string;
	client_name: string;
	description: string;
	status: WorkOrderStatus;
}

export interface CardWorkOrder {
	work_order: WorkOrderReference | null;
	can_assign: boolean;
}

const path = (slug: string, issueId: string) => `/api/workspaces/${slug}/commercial/cards/${issueId}/work-order`;

export function getCardWorkOrder(slug: string, issueId: string) {
	return api.get<CardWorkOrder>(path(slug, issueId));
}

export function assignCardWorkOrder(slug: string, issueId: string, workOrderId: string) {
	return api.patch<CardWorkOrder>(path(slug, issueId), { work_order_id: workOrderId });
}

export async function activeWorkOrderOptions(slug: string, projectId: string) {
	const orders = await listWorkOrders(slug, projectId, { status: 'active' });
	return orders.filter((order) => order.status === 'active').map((order) => ({
		value: order.id,
		label: order.code + ' · ' + order.description
	}));
}
