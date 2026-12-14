import { api } from './client';
import { workOrderPath } from './work-orders';

export interface WorkOrderActivity {
	id: string;
	identifier: string;
	title: string;
	status: string;
}

export interface WorkOrderActuals {
	total_minutes: number;
	people: { author_id: string; author_name: string; minutes: number }[];
}

export function listWorkOrderActivities(slug: string, order: string) {
	return api.get<WorkOrderActivity[]>(workOrderPath(slug, order) + '/activities');
}

export function getWorkOrderActuals(slug: string, order: string, from: string, to: string) {
	const query = new URLSearchParams();
	if (from) query.set('from', from);
	if (to) query.set('to', to);
	const suffix = query.size ? '?' + query.toString() : '';
	return api.get<WorkOrderActuals>(workOrderPath(slug, order) + '/actuals' + suffix);
}
