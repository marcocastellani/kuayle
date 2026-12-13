import { expect, test } from '@playwright/test';

for (const width of [390, 1280]) {
	test(`client registry supports creation and archiving at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 800 });
		const workspace = { id: 'studio', slug: 'studio', name: 'Studio', owner_id: 'lee', current_user_role: 'owner' };
		const user = { id: 'lee', name: 'Lee', email: 'lee@example.test' };
		let clients: { id: string; active: boolean; name: string }[] = [];
		await page.routeWebSocket('**/ws', () => {});
		await page.route('**/api/**', async (route) => {
			const request = route.request();
			const path = new URL(request.url()).pathname;
			if (path === '/api/auth/me') return route.fulfill({ json: user });
			if (path === '/api/workspaces') return route.fulfill({ json: [workspace] });
			if (path === '/api/workspaces/studio') return route.fulfill({ json: workspace });
			if (path === '/api/notifications') return route.fulfill({ json: { notifications: [], unread_count: 0 } });
			if (path === '/api/workspaces/studio/commercial/access')
				return route.fulfill({ json: { clients_read: true, clients_write: true } });
			if (path === '/api/workspaces/studio/clients') {
				if (request.method() === 'POST') {
					const client = {
						id: 'one',
						active: true,
						code: null,
						vat_number: null,
						notes: null,
						...request.postDataJSON()
					};
					clients.push(client);
					return route.fulfill({ status: 201, json: client });
				}
				return route.fulfill({ json: clients });
			}
			if (path === '/api/workspaces/studio/clients/one' && request.method() === 'PUT') {
				clients[0] = { ...clients[0], ...request.postDataJSON() };
				return route.fulfill({ json: clients[0] });
			}
			if (path === '/api/config' || path === '/api/preferences') return route.fulfill({ json: {} });
			return route.fulfill({ json: [] });
		});
		await page.goto('/studio/settings/clients');
		await page.getByLabel('Client name').fill('Acme');
		await page.getByRole('button', { name: 'Add client' }).click();
		await expect(page.getByText('Acme', { exact: true })).toBeVisible();
		await page.getByRole('button', { name: 'Archive Acme' }).click();
		await expect(page.getByText('Archived', { exact: true })).toBeVisible();
	});
}

test('a read-only member sees clients without write controls', async ({ page }) => {
	const base = '/api/workspaces/studio';
	const workspace = { id: 'studio', slug: 'studio', name: 'Studio', current_user_role: 'member' };
	await page.routeWebSocket('**/ws', () => {});
	await page.route('**/api/**', (route) => {
		const path = new URL(route.request().url()).pathname;
		if (path === '/api/auth/me')
			return route.fulfill({ json: { id: 'member', name: 'Member', email: 'member@example.test' } });
		if (path === '/api/workspaces') return route.fulfill({ json: [workspace] });
		if (path === base) return route.fulfill({ json: workspace });
		if (path === base + '/commercial/access')
			return route.fulfill({ json: { clients_read: true, clients_write: false } });
		if (path === base + '/clients') return route.fulfill({ json: [{ id: 'one', name: 'Acme', active: true }] });
		if (path === '/api/notifications') return route.fulfill({ json: { notifications: [], unread_count: 0 } });
		if (path === '/api/config' || path === '/api/preferences') return route.fulfill({ json: {} });
		return route.fulfill({ json: [] });
	});
	await page.goto('/studio/settings/clients');
	await expect(page.getByText('Acme', { exact: true })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Add client' })).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Archive Acme' })).toHaveCount(0);
});
