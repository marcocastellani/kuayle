import { api } from './client';

export interface CardTimeEntry {
	budget_exceeded?: boolean;
	id: string;
	work_order_id: string;
	worked_on: string;
	minutes: number;
	note: string;
}

export type CardTimeInput = Pick<CardTimeEntry, 'worked_on' | 'minutes' | 'note'> & {
	request_id: string;
};

const path = (slug: string, issueId: string) => `/api/workspaces/${slug}/commercial/cards/${issueId}/time-entries`;

export function listCardTime(slug: string, issueId: string) {
	return api.get<CardTimeEntry[]>(path(slug, issueId));
}

export function recordCardTime(slug: string, issueId: string, entry: CardTimeInput) {
	return api.post<CardTimeEntry>(path(slug, issueId), entry);
}
