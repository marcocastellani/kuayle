import { expect, test } from '@playwright/test';

test('the customer card summarizes the authorized work orders of every accessible project', async ({ page }) => {
	const workspace = { id: 'studio', slug: 'studio', name: 'Studio', owner_id: 'lee', current_user_role: 'member' };
	const order = (code: string, fields: Record<string, unknown>) => ({
		id: code.toLowerCase(), project_id: 'p-' + code, client_id: 'acme', client_name: 'Acme', code,
		description: code + ' work', starts_on: null, due_on: null, model: 'fixed', budget_minutes: 600,
		status: 'active', can_edit: false, can_manage_status: false, ...fields
	});
	const requests: URLSearchParams[] = [];
	await page.routeWebSocket('**/ws', () => {});
	await page.route('**/api/**', (route) => {
		const url = new URL(route.request().url());
		const path = url.pathname;
		const json = (value: unknown) => route.fulfill({ json: value });
		if (path === '/api/auth/me') return json({ id: 'lee', name: 'Lee', email: 'lee@example.test' });
		if (path === '/api/workspaces') return json([workspace]);
		if (path === '/api/workspaces/studio') return json(workspace);
		if (path === '/api/notifications') return json({ notifications: [], unread_count: 0 });
		if (path === '/api/workspaces/studio/commercial/access') return json({ clients_read: true });
		if (path === '/api/workspaces/studio/clients') return json([{ id: 'acme', active: true, name: 'Acme' }]);
		if (path === '/api/workspaces/studio/commercial/work-orders') {
			requests.push(url.searchParams);
			// The API returns only authorized rows, with amounts only where rates are readable.
			return json([
				order('COM-1', { project_name: 'Website', amount_cents: 100000, value_cents: 100000, consumed_minutes: 540, available_minutes: 60, billing_status: 'partially_billed' }),
				// An hourly order is valued at its rate times the hours booked so far.
				order('COM-2', { project_name: 'Support', model: 'hourly', amount_cents: 6000, value_cents: 18000, consumed_minutes: 180, available_minutes: 120, billing_status: 'billed', status: 'closed' }),
				order('COM-3', { project_name: 'Audit', budget_minutes: null, consumed_minutes: 60, model: 'internal' }),
				// Rates of this project are not readable: no value reaches the reader.
				order('COM-4', { project_name: 'Hosting', model: 'hourly', budget_minutes: null, consumed_minutes: 0 })
			]);
		}
		if (path === '/api/config' || path === '/api/preferences') return json({});
		return json([]);
	});

	await page.goto('/studio/settings/clients');
	await page.getByRole('button', { name: 'Divisions and contacts' }).click();
	const history = page.getByRole('region', { name: 'Work order history' });
	await expect(history.getByRole('link', { name: 'COM-1', exact: true })).toBeVisible();
	expect(requests.at(-1)?.get('client_id')).toBe('acme');
	expect(requests.at(-1)?.has('project_id')).toBe(false);

	const summary = history.getByRole('definition');
	await expect(history.getByText('Work orders: 4', { exact: true })).toBeVisible();
	await expect(summary).toContainText(['€1,180.00', '13 hr', '3 hr']);
	await expect(history.getByText('Work orders whose value you cannot see, not included: 1.')).toBeVisible();
	await expect(history.getByText('Partially billed: 1', { exact: true })).toBeVisible();
	await expect(history.getByText('Billed: 1', { exact: true })).toBeVisible();
	await expect(history.getByRole('row', { name: /COM-2.*Support.*Closed.*€180\.00.*3 hr.*Billed/ })).toBeVisible();
	await expect(history.getByRole('row', { name: /COM-4.*Hosting.*—/ })).toBeVisible();
	await expect(history.getByRole('row', { name: /COM-3.*Audit.*1 hr/ })).toBeVisible();
});
