import { api } from './client';
import type { DocumentKind, Offer } from './commercial';
import { workOrderPath, type WorkOrder, type WorkOrderModel } from './work-orders';

export interface WorkOrderAttachment {
	id: string;
	filename: string;
	uploaded_at: string;
}

export interface WorkOrderTermsChange {
	previous_model: WorkOrderModel;
	model: WorkOrderModel;
	previous_amount_cents: number;
	amount_cents: number;
	actor_name: string | null;
	changed_at: string;
}

export interface WorkOrderOverview {
	order: WorkOrder;
	project_name: string;
	managers: { name: string; profile: 'pm' | 'account' | 'lead' }[];
	offer?: Offer;
	shared_documents?: DocumentKind[];
	attachments?: WorkOrderAttachment[];
	can_attach: boolean;
	can_read_economics: boolean;
	changes?: WorkOrderTermsChange[];
}

export function getWorkOrderOverview(slug: string, orderId: string) {
	return api.get<WorkOrderOverview>(workOrderPath(slug, orderId) + '/overview');
}

export function workOrderDocumentPath(slug: string, orderId: string, documentId?: string) {
	const path = workOrderPath(slug, orderId) + '/documents';
	return documentId ? path + '/' + documentId : path;
}

export function uploadWorkOrderDocument(slug: string, orderId: string, file: File) {
	const form = new FormData();
	form.set('file', file);
	return api.fetch<WorkOrderAttachment>(workOrderDocumentPath(slug, orderId), { method: 'POST', body: form });
}
