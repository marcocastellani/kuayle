import { expect, test, type Page } from '@playwright/test';

const workspace = '/api/workspaces/studio';
const commercial = workspace + '/commercial';
const detail = commercial + '/work-orders/delivery';
const path = '/studio/projects/work-orders/delivery?project=p1&customer=Acme';
const topLevel = { id: 'studio', slug: 'studio', name: 'Studio', current_user_role: 'member' };

async function mockOverview(page: Page, allowed: boolean) {
	await page.routeWebSocket('**/ws', () => {});
	await page.route('**/api/**', async (route) => {
		const url = new URL(route.request().url());
		const json = (data: unknown, status = 200) => route.fulfill({ json: data, status });
		if (url.pathname === '/api/auth/me') return json({ id: 'me', name: 'Ada', email: 'ada@example.test' });
		if (url.pathname === '/api/workspaces') return json([topLevel]);
		if (url.pathname === workspace) return json(topLevel);
		if (url.pathname === detail + '/overview') {
			return json({
				order: {
					id: 'delivery', project_id: 'p1', client_id: 'acme', client_name: 'Acme',
					code: 'COM-17', description: 'First installation', status: 'active', model: 'fixed',
					starts_on: '2026-03-15', due_on: '2026-04-15', budget_minutes: 120, can_edit: false,
					...(allowed ? { amount_cents: 51000, offer_id: 'offer-17' } : {})
				},
				project_name: 'Delivery',
				managers: [{ name: 'Ada Rossi', profile: 'pm' }],
				can_attach: false,
				can_read_economics: allowed,
				...(allowed ? {
					offer: { id: 'offer-17', client_id: 'acme', code: 'OF-17', accepted_on: '2026-03-01', purchase_order: 'PO-3' },
					shared_documents: ['offer'],
					attachments: [{ id: 'local', filename: 'Installation notes.txt', uploaded_at: '2026-03-15T12:00:00Z' }],
					changes: [{ actor_name: 'Ada Rossi', changed_at: '2026-03-15T12:00:00Z', previous_model: 'fixed', model: 'fixed', previous_amount_cents: 42000, amount_cents: 51000 }]
				} : {})
			});
		}
		if (url.pathname === detail + '/economics') {
			return allowed ? json({
				budget_minutes: 120, revenue_cents: 51000, cost_cents: 25000, margin_cents: 26000,
				billing_status: 'partially_billed', billed_minutes: 60,
				can_read_costs: true, can_edit_cost: false, can_confirm_billing: false
			}) : json({}, 403);
		}
		if (url.pathname === detail + '/activities') {
			return json([{ id: 'card', identifier: 'ENG-7', title: 'Installation', status: 'In progress' }]);
		}
		if (url.pathname === detail + '/actuals') {
			const filtered = url.searchParams.get('from') === '2026-03-01' && url.searchParams.get('to') === '2026-03-31';
			return json(filtered ? {
				total_minutes: 120, people: [{ author_id: 'a', author_name: 'Ada Rossi', minutes: 120 }]
			} : {
				total_minutes: 300, people: [
					{ author_id: 'a', author_name: 'Ada Rossi', minutes: 120 },
					{ author_id: 'b', author_name: 'Bea Bianchi', minutes: 180 }
				]
			});
		}
		if (url.pathname === detail + '/documents/local') {
			return route.fulfill({ status: 200, body: 'Installation only', headers: {
				'Content-Type': 'application/octet-stream',
				'Content-Disposition': 'attachment; filename="Installation notes.txt"'
			}});
		}
		if (url.pathname === commercial + '/offers/offer-17/documents/offer') {
			return json({ error: { code: 'NOT_FOUND' } }, 404);
		}
		if (url.pathname === '/api/notifications') return json({ notifications: [], unread_count: 0 });
		if (url.pathname === '/api/config' || url.pathname === '/api/preferences') return json({});
		return json([]);
	});
}

test('reads project managers, order-specific changes and differently scoped documents', async ({ page }) => {
	await mockOverview(page, true);
	await page.goto(path);
	await expect(page.getByRole('heading', { name: 'COM-17' })).toBeVisible();
	await expect(page.getByText('First installation')).toBeVisible();
	const overview = page.getByRole('tabpanel', { name: 'Overview' });
	await expect(overview.getByText('Ada Rossi · Project manager')).toBeVisible();
	await expect(overview.getByText('OF-17')).toBeVisible();
	await expect(overview.getByText('€510.00')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Work orders', exact: true })).toHaveAttribute('href', '/studio/projects/work-orders?project=p1&customer=Acme');
	await page.getByRole('tab', { name: 'Documents' }).click();
	await expect(page.getByRole('heading', { name: 'Work order attachments' })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Shared offer documents' })).toBeVisible();
	const event = page.waitForEvent('download');
	await page.getByRole('button', { name: 'Installation notes.txt' }).click();
	expect((await event).suggestedFilename()).toBe('Installation notes.txt');
	await page.getByRole('button', { name: 'Offer document' }).click();
	await expect(page.getByRole('tabpanel', { name: 'Documents' }).getByRole('alert')).toHaveText('Document unavailable.');
	await page.getByRole('tab', { name: 'Changes' }).click();
	const changes = page.getByRole('tabpanel', { name: 'Changes' });
	await expect(changes.getByText('€420.00')).toBeVisible();
	await expect(changes.getByText('€510.00')).toBeVisible();
});

test('does not present protected fields or tabs to a collaborator without access', async ({ page }) => {
	await mockOverview(page, false);
	await page.goto(path);
	await expect(page.getByRole('heading', { name: 'COM-17' })).toBeVisible();
	await expect(page.getByText('Acme', { exact: true })).toBeVisible();
	await expect(page.getByText('€510.00')).toHaveCount(0);
	await expect(page.getByText('OF-17')).toHaveCount(0);
	await expect(page.getByRole('tab', { name: 'Documents' })).toHaveCount(0);
	await expect(page.getByRole('tab', { name: 'Changes' })).toHaveCount(0);
	await expect(page.getByRole('tab', { name: 'Economics' })).toHaveCount(0);
});

test('shows only this order’s card statuses and work hours for the selected period', async ({ page }) => {
	await mockOverview(page, false);
	await page.goto(path);
	await page.getByRole('tab', { name: 'Activities' }).click();
	await expect(page.getByRole('link', { name: /ENG-7.*Installation/ })).toHaveAttribute('href', '/studio/issue/ENG-7');
	await expect(page.getByRole('tabpanel', { name: 'Activities' }).getByText('In progress')).toBeVisible();
	await page.getByRole('tab', { name: 'Actual hours' }).click();
	const actuals = page.getByRole('tabpanel', { name: 'Actual hours' });
	await expect(actuals.getByRole('cell', { name: 'Bea Bianchi' })).toBeVisible();
	await actuals.getByLabel('From').fill('2026-03-01');
	await actuals.getByLabel('To', { exact: true }).fill('2026-03-31');
	await actuals.getByRole('button', { name: 'Apply period' }).click();
	await expect(actuals.getByRole('cell', { name: 'Ada Rossi' })).toBeVisible();
	await expect(actuals.getByRole('cell', { name: 'Bea Bianchi' })).toHaveCount(0);
});

test('shows only this work order’s authorized economic values and billing status', async ({ page }) => {
	await mockOverview(page, true);
	await page.goto(path);
	await page.getByRole('tab', { name: 'Economics' }).click();
	const economics = page.getByRole('tabpanel', { name: 'Economics' });
	for (const value of ['€510.00', '€250.00', '€260.00', 'Partially billed']) {
		await expect(economics.getByText(value, { exact: true })).toBeVisible();
	}
	await expect(economics.getByRole('button', { name: 'Confirm billing' })).toHaveCount(0);
});
