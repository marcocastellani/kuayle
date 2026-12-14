import { api } from './client';
import { listWorkOrders, type WorkOrderStatus } from './work-orders';

export interface WorkOrderReference {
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
	can_transfer?: boolean;
}

export type WorkOrderTransferMode = 'remaining' | 'unbilled';

export interface WorkOrderTransferInput {
	card_ids: string[];
	destination_id: string;
	mode: WorkOrderTransferMode;
	preview: boolean;
	confirm_overrun: boolean;
	reason: string;
}

export interface WorkOrderTransferCard {
	card_id: string;
	identifier: string;
	title: string;
	source: WorkOrderReference | null;
	transferred_minutes: number;
	retained_minutes: number;
	remaining_minutes: number;
}

/** A selected card already on the destination: left unchanged. */
export interface WorkOrderTransferSkip {
	card_id: string;
	identifier: string;
	title: string;
}

export interface WorkOrderTransferPlan {
	destination: WorkOrderReference;
	mode: WorkOrderTransferMode;
	cards: WorkOrderTransferCard[];
	skipped: WorkOrderTransferSkip[];
	transferred_minutes: number;
	retained_minutes: number;
	remaining_minutes: number;
	commitment_minutes: number;
	available_minutes?: number;
	overrun_minutes: number;
	applied: boolean;
}

export interface WorkOrderTransferRecord {
	id: string;
	card_id: string;
	source_id: string | null;
	source_code: string | null;
	destination_id: string;
	destination_code: string;
	mode: WorkOrderTransferMode;
	transferred_minutes: number;
	retained_minutes: number;
	reason: string;
	actor_id: string;
	actor_name: string;
	changed_at: string;
}

/** Previews or applies a transfer. A refused overrun rejects with the plan to confirm. */
export function transferCardsToWorkOrder(slug: string, projectId: string, input: WorkOrderTransferInput) {
	return api.post<WorkOrderTransferPlan>(`/api/workspaces/${slug}/commercial/projects/${projectId}/work-order-transfers`, input);
}

export function cardWorkOrderTransfers(slug: string, issueId: string) {
	return api.get<WorkOrderTransferRecord[]>(`/api/workspaces/${slug}/commercial/cards/${issueId}/work-order-transfers`);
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


interface CardWorkOrderIndicator {
	card_id: string;
	work_order: WorkOrderReference | null;
}

export async function cardWorkOrderIndicators(slug: string, ids: string[], signal: AbortSignal) {
	const pending: Promise<CardWorkOrderIndicator[]>[] = [];
	for (let start = 0; start < ids.length; start += 200) {
		pending.push(api.post<CardWorkOrderIndicator[]>(
			`/api/workspaces/${slug}/commercial/cards/work-order-indicators`,
			{ card_ids: ids.slice(start, start + 200) },
			{ signal }
		));
	}
	const pages = await Promise.all(pending);
	return new Map(pages.flat().map((entry) => [entry.card_id, entry.work_order]));
}
