import { expect, test, type Page } from '@playwright/test';

const root = '/api/workspaces/studio';
const workOrdersPath = root + '/commercial/work-orders';
const workspace = { id: 'studio', slug: 'studio', name: 'Studio', current_user_role: 'member' };
const projects = [
	{ id: 'p1', name: 'Delivery', status: 'planned' },
	{ id: 'p2', name: 'Support', status: 'planned' }
];

type Order = {
	id: string;
	project_id: string;
	client_id: string;
	client_name: string;
	offer_id?: string | null;
	code: string;
	description: string;
	starts_on: string | null;
	due_on: string | null;
	model: 'fixed' | 'hourly';
	amount_cents?: number;
	budget_minutes: number | null;
	status: 'draft';
	can_edit: boolean;
};

async function mockRegistry(page: Page, mayManage: boolean, orders: Order[] = []) {
	await page.routeWebSocket('**/ws', () => {});
	await page.route('**/api/**', async (route) => {
		const request = route.request();
		const url = new URL(request.url());
		const path = url.pathname;
		const json = (data: unknown, status = 200) => route.fulfill({ json: data, status });
		if (path === '/api/auth/me') return json({ id: 'user', name: 'User', email: 'user@example.test' });
		if (path === '/api/workspaces') return json([workspace]);
		if (path === root) return json(workspace);
		if (path === root + '/projects') return json(projects);
		if (path === root + '/projects/p1') return json(projects[0]);
		if (path === root + '/commercial/projects/p1/budget') return json({ operating_minutes: null, commercial_minutes: 0, uncovered_minutes: null, can_edit: false });
		if (path === root + '/issues') return json({ data: [], total_count: 0, page: 1, per_page: 50, has_more: false });
		if (path === root + '/commercial/access') {
			const writable = mayManage && url.searchParams.get('project_id') === 'p1';
			return json({ rates_write: writable, rates_read: writable, clients_read: true, offers_read: writable });
		}
		if (path === root + '/clients') return json([{ id: 'acme', name: 'Acme', active: true }]);
		if (path === root + '/commercial/offers') {
			return json([{ id: 'offer', client_id: 'acme', code: 'OF-12', accepted_on: '2026-06-01', purchase_order: '' }]);
		}
		if (path === workOrdersPath || path.startsWith(workOrdersPath + '/')) {
			const order = orders.find(({ id }) => path === workOrdersPath + '/' + id);
			const deny = () => json({ error: { code: 'FORBIDDEN' } }, 403);
			if (request.method() === 'GET') {
				const project = url.searchParams.get('project_id');
				const redact = (item: Order) =>
					mayManage && item.project_id === 'p1' ? item :
						{ ...item, can_edit: false, offer_id: undefined, amount_cents: undefined };
				if (path !== workOrdersPath) return order ? json(redact(order)) : json({}, 404);
				return json(orders.filter((item) => !project || item.project_id === project).map(redact));
			}
			const body = request.postDataJSON();
			if (!mayManage || (order?.project_id ?? body.project_id) !== 'p1') return deny();
			if (body.code && orders.some((item) => item !== order && item.code === body.code))
				return json({ error: { code: 'WORK_ORDER_CODE_CONFLICT' } }, 409);
			if (request.method() === 'PATCH' && order) {
				Object.assign(order, body);
				return json(order);
			}
			const created: Order = {
				...body,
				id: 'work-order-' + orders.length,
				client_name: 'Acme',
				code: body.code || 'COM-2026-0001',
				status: 'draft',
				can_edit: true
			};
			orders.push(created);
			return json(created, 201);
		}
		if (path === '/api/notifications') return json({ notifications: [], unread_count: 0 });
		if (path === '/api/config' || path === '/api/preferences') return json({});
		return json([]);
	});
}

const otherOrder: Order = {
	id: 'other',
	project_id: 'p2',
	client_id: 'acme',
	client_name: 'Acme',
	code: 'SUP-12',
	description: 'Private support terms',
	starts_on: null,
	due_on: null,
	model: 'fixed',
	amount_cents: 9437321,
	budget_minutes: null,
	status: 'draft',
	can_edit: false
};

for (const width of [390, 1280]) {
	test('one project can create independent work orders from one accepted offer at ' + width + 'px', async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		const orders = [{ ...otherOrder }];
		await mockRegistry(page, true, orders);

		await page.goto('/studio/projects/p1');
		await page.getByRole('link', { name: 'Work orders', exact: true }).click();
		await expect(page.getByRole('heading', { name: 'Work orders' })).toBeVisible();
		await expect(page.getByText('SUP-12')).toHaveCount(0);

		async function choose(label: string, value: string) {
			await page.getByRole('dialog').getByRole('combobox', { name: label, exact: true }).click();
			await page.getByRole('option', { name: value, exact: true }).click();
		}
		const add = page.getByRole('button', { name: 'New work order' });
		const form = page.getByRole('dialog');
		await add.click();
		await choose('Customer', 'Acme');
		await choose('Accepted offer', 'OF-12');
		await form.getByLabel('Description').fill('Website delivery');
		await form.getByLabel('Start date').fill('2026-06-01');
		await form.getByLabel('Due date').fill('2026-07-01');
		await form.getByLabel('Agreed price (€)').fill('1200.50');
		await form.getByRole('button', { name: 'Save', exact: true }).click();
		await expect(page.getByText('COM-2026-0001', { exact: true })).toBeVisible();

		await add.click();
		await choose('Customer', 'Acme');
		await choose('Accepted offer', 'OF-12');
		await choose('Commercial model', 'Hourly');
		await form.getByLabel('Work order code').fill('COM-2026-0001');
		await form.getByLabel('Description').fill('On-call support');
		await form.getByLabel('Hourly rate (€)').fill('100');
		await form.getByRole('button', { name: 'Save', exact: true }).click();
		await expect(form.getByRole('alert')).toHaveText('This work order code is already in use.');
		await form.getByLabel('Work order code').fill('CUSTOM-42');
		await form.getByRole('button', { name: 'Save', exact: true }).click();
		await expect(page.getByText('CUSTOM-42', { exact: true })).toBeVisible();

		await page.getByRole('button', { name: 'Edit COM-2026-0001' }).click();
		await expect(form.getByLabel('Description')).toHaveValue('Website delivery');
		await form.getByLabel('Description').fill('Website and training');
		await form.getByRole('button', { name: 'Save', exact: true }).click();
		await expect(page.getByText('Website and training', { exact: true })).toBeVisible();
		await expect(page.getByText('On-call support', { exact: true })).toBeVisible();
		expect(orders.slice(1)).toMatchObject([
			{ project_id: 'p1', client_id: 'acme', offer_id: 'offer', model: 'fixed', amount_cents: 120050, starts_on: '2026-06-01', due_on: '2026-07-01' },
			{ project_id: 'p1', client_id: 'acme', offer_id: 'offer', model: 'hourly', amount_cents: 10000, description: 'On-call support' }
		]);
	});
}

test('a collaborator sees the global list without editing controls or commercial amounts', async ({ page }) => {
	await mockRegistry(page, false, [{ ...otherOrder }]);
	await page.goto('/studio/projects');
	await page.getByRole('link', { name: 'Work orders', exact: true }).click();
	await expect(page.getByText('SUP-12', { exact: true })).toBeVisible();
	await expect(page.getByText('Acme', { exact: true })).toBeVisible();
	await expect(page.getByText(/94,373/)).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Edit SUP-12' })).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'New work order' })).toHaveCount(0);
});
