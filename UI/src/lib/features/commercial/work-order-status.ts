import type { WorkOrderStatus } from '$lib/api/work-orders';
import { m } from '$lib/features/i18n/messages';

export function workOrderStatusLabel(status: WorkOrderStatus) {
	return m[`work_orders.${status}`]();
}
