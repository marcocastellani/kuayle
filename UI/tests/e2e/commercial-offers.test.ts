import { expect, test } from '@playwright/test';

test('an accepted offer supplies distinct fixed and hourly projects', async ({ page }) => {
	const base = '/api/workspaces/studio';
	const workspace = { id: 'studio', slug: 'studio', name: 'Studio', current_user_role: 'owner' };
	const client = { id: 'acme', name: 'Acme', active: true };
	const projects = [
		{ id: 'fixed', name: 'Delivery' },
		{ id: 'hourly', name: 'Support' }
	];
	let offers: { id: string; code: string }[] = [];
	const agreements = new Map<string, Record<string, unknown>>();
	await page.routeWebSocket('**/ws', () => {});
	await page.route('**/api/**', async (route) => {
		const req = route.request();
		const path = new URL(req.url()).pathname;
		const json = (data: unknown) => route.fulfill({ json: data });
		if (path === '/api/auth/me') return json({ id: 'user', name: 'Owner', email: 'owner@example.test' });
		if (path === '/api/workspaces') return json([workspace]);
		if (path === base) return json(workspace);
		if (path === base + '/projects') return json(projects);
		if (path === base + '/clients') return json([client]);
		if (path === base + '/commercial/access')
			return json({
				clients_read: true,
				clients_write: true,
				offers_read: true,
				offers_write: true,
				rates_read: true,
				rates_write: true
			});
		if (path === base + '/commercial/offers') {
			if (req.method() === 'POST') {
				const offer = { ...req.postDataJSON(), id: 'offer' };
				offers = [offer];
				return route.fulfill({ status: 201, json: offer });
			}
			return json(offers);
		}
		if (path === base + '/commercial/offers/offer/documents/offer') {
			if (req.method() === 'PUT') {
				return agreements.size
					? route.fulfill({ status: 204 })
					: route.fulfill({ status: 409, json: { error: { code: 'OFFER_NOT_LINKED' } } });
			}
			if (!agreements.size) return route.fulfill({ status: 404, json: {} });
			return route.fulfill({
				body: 'Fictional PDF',
				headers: {
					'Content-Disposition': "attachment; filename*=UTF-8''Offerta%20societ%C3%A0.pdf",
					'Content-Type': 'application/octet-stream'
				}
			});
		}

		const project = projects.find(({ id }) => path === base + '/commercial/projects/' + id);
		if (project) {
			if (req.method() === 'POST') {
				const agreement = req.postDataJSON();
				agreements.set(project.id, {
					...agreement,
					offer: offers[0],
					changes: [],
					current_amount_cents: agreement.amount_cents
				});
				return route.fulfill({ status: 201, json: agreement });
			}
			if (agreements.has(project.id)) return json(agreements.get(project.id));
			return route.fulfill({ status: 404, json: {} });
		}
		if (path === '/api/notifications') return json({ notifications: [], unread_count: 0 });
		if (path === '/api/config' || path === '/api/preferences') return json({});
		return json([]);
	});

	await page.goto('/studio/settings/commercial');
	async function choose(label: string, value: string) {
		await page.getByRole('combobox', { name: label, exact: true }).click();
		await page.getByRole('option', { name: value, exact: true }).click();
	}
	await choose('Customer', 'Acme');
	await page.getByLabel('Offer code').fill('OF-12');
	await page.getByLabel('Accepted on').fill('2026-06-01');
	await page.getByRole('button', { name: 'Add accepted offer' }).click();
	const documents = page.getByRole('combobox', { name: 'Offer documents' }).locator('..');
	const file = documents.getByLabel('Upload · Offer document', { exact: true });
	await file.setInputFiles({ name: 'offer.pdf', mimeType: 'application/pdf', buffer: Buffer.from('Fictional PDF') });
	await file.locator('..').getByRole('button', { name: 'Upload', exact: true }).click();
	await expect(documents.getByRole('alert')).toHaveText(/Link the offer to its projects/);
	for (const [project, model, amount] of [
		['Delivery', 'Fixed price', '15000'],
		['Support', 'Hourly', '100']
	]) {
		await choose('Project', project);
		await choose('Accepted offer', 'OF-12 · Acme');
		await choose('Commercial model', model);
		await page.getByLabel('Price or hourly rate (€)').fill(amount);
		await page.getByRole('button', { name: 'Link agreement' }).click();
		await expect(page.getByRole('heading', { name: 'Current agreement' })).toBeVisible();
	}
	await file.locator('..').getByRole('button', { name: 'Upload', exact: true }).click();
	await expect(documents.getByRole('status')).toHaveText('Document saved.');
	const downloaded = page.waitForEvent('download');
	await documents.getByRole('button', { name: 'Offer document', exact: true }).click();
	expect((await downloaded).suggestedFilename()).toBe('Offerta società.pdf');
	expect(agreements.get('fixed')).toMatchObject({ offer_id: 'offer', amount_cents: 1500000, model: 'fixed' });
	expect(agreements.get('hourly')).toMatchObject({ offer_id: 'offer', amount_cents: 10000, model: 'hourly' });
});
