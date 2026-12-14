import { api } from './client';
export interface Client {
	id: string;
	name: string;
	active: boolean;
	code: string | null;
	vat_number: string | null;
	notes: string | null;
}
export const listClients = (slug: string) => api.get<Client[]>(`/api/workspaces/${slug}/clients`);
export const createClient = (slug: string, name: string) =>
	api.post<Client>(`/api/workspaces/${slug}/clients`, { name });
export const updateClient = (slug: string, client: Client) =>
	api.put<Client>(`/api/workspaces/${slug}/clients/${client.id}`, client);

export interface Division {
	id: string;
	name: string;
	description: string;
}
export interface Contact {
	id: string;
	division_id: string | null;
	first_name: string;
	last_name: string;
	role: string;
	email: string;
	phone: string;
}

const directoryPath = (slug: string, client: string) => `/api/workspaces/${slug}/clients/${client}`;
export const listDivisions = (slug: string, client: string) =>
	api.get<Division[]>(`${directoryPath(slug, client)}/divisions`);
export const listContacts = (slug: string, client: string) =>
	api.get<Contact[]>(`${directoryPath(slug, client)}/contacts`);

export function saveDivision(slug: string, client: string, data: Division) {
	const url = `${directoryPath(slug, client)}/divisions`;
	const { id, ...fields } = data;
	return id ? api.put<Division>(`${url}/${id}`, fields) : api.post<Division>(url, fields);
}
export function saveContact(slug: string, client: string, data: Contact) {
	const url = `${directoryPath(slug, client)}/contacts`;
	const { id, ...fields } = data;
	return id ? api.put<Contact>(`${url}/${id}`, fields) : api.post<Contact>(url, fields);
}
