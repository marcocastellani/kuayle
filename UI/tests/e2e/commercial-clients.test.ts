import { expect, test } from '@playwright/test';

for (const width of [390, 1280]) {
	test(`client registry supports client creation, directory entries and archiving at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 800 });
		const workspace = { id: 'studio', slug: 'studio', name: 'Studio', owner_id: 'lee', current_user_role: 'owner' };
		const user = { id: 'lee', name: 'Lee', email: 'lee@example.test' };
		let clients: { id: string; active: boolean; name: string }[] = [];
		const directory = { divisions: [] as Record<string, unknown>[], contacts: [] as Record<string, unknown>[] };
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
			for (const resource of ['divisions', 'contacts'] as const) {
				if (path !== `/api/workspaces/studio/clients/one/${resource}`) continue;
				const entries = directory[resource];
				if (request.method() === 'GET') return route.fulfill({ json: entries });
				const body = request.postDataJSON();
				// The API accepts no ID on creation. A present ID must decode as a UUID.
				if (body.id === '') return route.fulfill({ status: 400, json: {} });
				const created = { ...body, id: `entry-${entries.length}` };
				entries.push(created);
				return route.fulfill({ status: 201, json: created });
			}
			if (path === '/api/config' || path === '/api/preferences') return route.fulfill({ json: {} });
			return route.fulfill({ json: [] });
		});
		await page.goto('/studio/settings/clients');
		await page.getByLabel('Client name').fill('Acme');
		await page.getByRole('button', { name: 'Add client' }).click();
		await expect(page.getByText('Acme', { exact: true })).toBeVisible();
		await page.getByRole('button', { name: 'Divisions and contacts' }).click();
		await expect(page.getByRole('heading', { name: 'Divisions', exact: true })).toBeVisible();
		await expect(page.getByRole('textbox', { name: 'Division', exact: true })).toBeHidden();
		await expect(page.getByLabel('First name')).toBeHidden();

		const addDivision = page.getByRole('button', { name: 'Add division' });
		await addDivision.click();
		const divisionName = page.getByRole('textbox', { name: 'Division', exact: true });
		await expect(divisionName).toBeFocused();
		await divisionName.fill('Finance');
		await page.getByRole('button', { name: 'Save', exact: true }).click();
		await expect(page.getByText('Finance', { exact: true })).toBeVisible();
		await expect(addDivision).toBeFocused();

		const addContact = page.getByRole('button', { name: 'Add contact' });
		await addContact.click();
		await expect(page.getByLabel('First name')).toBeFocused();
		await expect(page.getByLabel('Email', { exact: true })).toBeHidden();
		await page.getByLabel('First name').fill('Ada');
		await page.getByLabel('Last name').fill('Demo');
		await page.getByRole('combobox', { name: 'Division', exact: true }).click();
		await page.getByRole('option', { name: 'Finance', exact: true }).click();
		await page.getByRole('button', { name: 'Optional details' }).click();
		await page.getByLabel('Email', { exact: true }).fill('ada@example.test');
		await page.getByRole('button', { name: 'Save', exact: true }).click();
		const finance = page.getByRole('article', { name: 'Finance', exact: true });
		await expect(finance.getByText('Ada Demo', { exact: true })).toBeVisible();
		await expect(page.getByText('Ada Demo', { exact: true })).toHaveCount(1);
		await expect(directory.contacts[0]).toMatchObject({
			division_id: directory.divisions[0].id,
			email: 'ada@example.test'
		});
		await page.getByRole('button', { name: 'Edit Ada Demo' }).click();
		await expect(page.getByLabel('First name')).toHaveValue('Ada');
		await page.getByRole('button', { name: 'Cancel' }).click();
		await expect(page.getByLabel('First name')).toBeHidden();

		await addContact.click();
		await page.getByLabel('First name').fill('Luca');
		await page.getByLabel('Last name').fill('Test');
		await page.getByRole('button', { name: 'Save', exact: true }).click();
		const independent = page.getByRole('region', { name: 'Contacts without a division' });
		await expect(independent.getByText('Luca Test', { exact: true })).toBeVisible();
		await expect(finance.getByText('Luca Test', { exact: true })).toHaveCount(0);

		await page.getByRole('button', { name: 'Actions for Acme' }).click();
		await page.getByRole('menuitem', { name: 'Archive', exact: true }).click();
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
	await expect(page.getByRole('button', { name: 'Actions for Acme' })).toHaveCount(0);
});
