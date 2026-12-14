import { api } from './client';

export type CommercialAccess = Record<
	'clients_read' | 'clients_write' | 'offers_read' | 'offers_write' | 'rates_read' | 'rates_write' | 'work_assign',
	boolean
>;
export interface Offer {
	id: string;
	client_id: string;
	code: string;
	accepted_on: string;
	purchase_order: string;
}
export interface Agreement {
	offer_id: string;
	model: 'fixed' | 'hourly';
	amount_cents: number;
	budget_minutes: number | null;
	division_id: string | null;
	primary_contact_id: string | null;
	other_contact_ids: string[];
}
export interface ChangeInput {
	request_id?: string;
	approved_on: string;
	reference: string;
	description: string;
	amount_delta_cents: number;
	minutes_delta: number;
	rate_cents?: number;
	effective_on?: string;
}
export interface Terms extends Agreement {
	offer: Offer;
	current_amount_cents: number;
	current_budget_minutes: number | null;
	changes: (ChangeInput & { actor_id: string; recorded_at: string })[];
}
export type DocumentKind = 'offer' | 'order';

const root = (slug: string) => `/api/workspaces/${slug}/commercial`;
export const commercialAccess = (slug: string, project = '') =>
	api.get<CommercialAccess>(`${root(slug)}/access${project ? `?project_id=${encodeURIComponent(project)}` : ''}`);
export const listOffers = (slug: string, project = '') =>
	api.get<Offer[]>(`${root(slug)}/offers${project ? `?project_id=${encodeURIComponent(project)}` : ''}`);
export const addOffer = (slug: string, data: Omit<Offer, 'id'>) => api.post<Offer>(`${root(slug)}/offers`, data);
export const getTerms = (slug: string, project: string) => api.get<Terms>(`${root(slug)}/projects/${project}`);
export const linkAgreement = (
	slug: string,
	project: string,
	data: Omit<Agreement, 'offer_id'> & { offer_id?: string; new_offer?: Omit<Offer, 'id'> }
) => api.post<Agreement>(`${root(slug)}/projects/${project}`, data);
export const recordChange = (slug: string, project: string, data: ChangeInput) =>
	api.post<ChangeInput>(`${root(slug)}/projects/${project}/changes`, data);

export function documentPath(slug: string, offer: string, kind: DocumentKind, project = '') {
	return `${root(slug)}/offers/${offer}/documents/${kind}${project ? `?project_id=${encodeURIComponent(project)}` : ''}`;
}

export function uploadDocument(slug: string, offer: string, kind: DocumentKind, file: File, project = '') {
	const form = new FormData();
	form.set('file', file);
	return api.fetch<void>(documentPath(slug, offer, kind, project), { method: 'PUT', body: form });
}
