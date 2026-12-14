import { expect, test, type Page } from '@playwright/test';

const workspace = { id: 'studio', slug: 'studio', name: 'Studio', current_user_role: 'member' };
const root = '/api/workspaces/studio';
const listPage = '/studio/projects/work-orders';
const projects = [{ id: 'p1', name: 'Delivery' }, { id: 'p2', name: 'Support' }];

type MockOrder = {
	id: string;
	project_id: string;
	code: string;
	client_name: string;
	client_id: string;
	description: string;
	model: 'fixed' | 'hourly';
	status: 'active' | 'suspended' | 'closed';
	amount_cents?: number;
	available_minutes?: number;
	budget_minutes?: number | null;
	consumed_minutes?: number;
	planned_minutes?: number;
	budget_status?: "regular" | "attention" | "over_budget";
	forecast_overrun_minutes?: number;
	billing_status?: string;
};

function order(index: number, patch: Partial<MockOrder> = {}): MockOrder {
	return {
		id: 'item-' + index,
		project_id: 'p1',
		code: 'WO-' + String(index).padStart(3, '0'),
		client_id: 'acme',
		client_name: 'Acme Studio',
		description: 'Delivery ' + index,
		model: 'fixed',
		status: 'active',
		...patch
	};
}

async function mockList(page: Page, allOrders: MockOrder[]) {
	let actor = 'manager';
	let rates = true;
	const prefs = new Map<string, Record<string, unknown>>();
	const queries: URLSearchParams[] = [];
	let exported: URLSearchParams | undefined;
	await page.routeWebSocket('**/ws', () => {});
	await page.route('**/api/**', (route) => {
		const request = route.request();
		const { pathname, searchParams } = new URL(request.url());
		const json = (value: unknown) => route.fulfill({ json: value });
		if (pathname === '/api/auth/me') return json({ id: actor, name: actor, email: actor + '@example.test' });
		if (pathname === '/api/workspaces') return json([workspace]);
		if (pathname === root) return json(workspace);
		if (pathname === root + '/projects') return json(projects);
		if (pathname === '/api/config') return json({});
		if (pathname === '/api/notifications') return json({ notifications: [], unread_count: 0 });
		if (pathname === '/api/preferences') {
			if (request.method() === 'PATCH') {
				prefs.set(actor, { ...prefs.get(actor), ...request.postDataJSON() });
			}
			return json(prefs.get(actor) ?? {});
		}
		if (pathname === root + '/commercial/access') return json({ rates_read: actor === 'manager' && rates });
		if (pathname === root + '/commercial/work-orders/export.xlsx') {
			exported = searchParams;
			return route.fulfill({
				body: 'Test workbook response',
				contentType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
				headers: { 'Content-Disposition': 'attachment; filename="work-orders.xlsx"' }
			});
		}
		if (pathname === root + '/commercial/work-orders') {
			queries.push(searchParams);
			let rows = allOrders.filter((order) => {
				const client = (searchParams.get('client') ?? '').toLowerCase();
				const workOrder = (searchParams.get('q') ?? '').toLowerCase();
				return order.client_name.toLowerCase().includes(client)
					&& (order.code.toLowerCase().includes(workOrder) || order.description.toLowerCase().includes(workOrder))
					&& (!searchParams.has('project_id') || searchParams.get('project_id') === order.project_id)
					&& (searchParams.get('hide_closed') !== 'true' || order.status !== 'closed');
			}).map((row) => ({
				...row,
				amount_cents: actor === 'manager' && rates ? row.amount_cents : undefined,
				billing_status: actor === 'manager' && rates ? row.billing_status : undefined
			}));
			if (searchParams.get('sort') === 'amount_desc') {
				rows = rows.toSorted((a, b) => (b.amount_cents ?? -1) - (a.amount_cents ?? -1));
			}
			const counts = {
				all: rows.length,
				active: rows.filter((item) => item.status === 'active').length,
				closed: rows.filter((item) => item.status === 'closed').length,
				suspended: rows.filter((item) => item.status === 'suspended').length,
				attention: rows.filter((item) => item.budget_status === 'attention').length,
				over_budget: rows.filter((item) => item.budget_status === 'over_budget').length
			};
			const quick = searchParams.get('quick');
			if (quick) rows = rows.filter((item) => item.status === quick || item.budget_status === quick);
			if (searchParams.get('include_counts') !== 'true') return json(rows);
			return json({ orders: rows, counts });
		}
		if (/\/commercial\/projects\/[^/]+\/budget$/.test(pathname)) return json({ can_edit: false });
		return json([]);
	});
	return {
		prefs,
		queries,
		exported: () => exported,
		useActor: (user: string) => { actor = user; },
		revokeRates: () => { rates = false; }
	};
}

test('global pagination reaches all 100 work orders once, with separate customer and order searches', async ({ page }) => {
	await mockList(page, Array.from({ length: 100 }, (_, index) =>
		index % 2 === 0
			? order(index)
			: order(index, { project_id: 'p2', client_id: 'beta', client_name: 'Beta', description: 'Acme comparison' })
	));
	await page.goto(listPage);
	const rows = page.getByRole('list', { name: 'Work orders', exact: true }).getByRole('link', { name: /^WO-/ });
	const codes: string[] = [];
	for (let current = 1; current <= 4; current++) {
		await expect(page.getByText('Page ' + current + ' of 4')).toBeVisible();
		codes.push(...await rows.allTextContents());
		if (current !== 4) await page.getByRole('button', { name: 'Next', exact: true }).click();
	}
	expect(codes).toHaveLength(100);
	expect(new Set(codes).size).toBe(100);
	await page.getByLabel('Search by customer name').fill('beta');
	await expect(page.getByText('Work orders: 50', { exact: true })).toBeVisible();
	await expect(page.getByRole('link', { name: 'WO-001' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'WO-000' })).toHaveCount(0);

	await page.getByLabel('Search by customer name').fill('');
	await page.getByLabel('Search by code or description').fill('Delivery 98');
	await expect(page.getByRole('link', { name: 'WO-098' })).toBeVisible();
	await expect(rows).toHaveCount(1);
	await page.reload();
	await expect(page.getByLabel('Search by code or description')).toHaveValue('Delivery 98');
	await expect(rows).toHaveCount(1);

	await page.goto(listPage + '?project=p2&q=Delivery%2098');
	await expect(page.getByText('No work orders.', { exact: true })).toBeVisible();
});

test('filter and grouping preferences persist per user, with commercial columns removed after revocation', async ({ page }) => {
	const fixture = await mockList(page, [
		order(1, { amount_cents: 32000, available_minutes: 120, billing_status: 'unbilled' }),
		order(2, { amount_cents: 79000, available_minutes: 60, billing_status: 'billed', status: 'closed' }),
		order(3, { amount_cents: 10000, available_minutes: 180, billing_status: 'unbilled' })
	]);
	fixture.prefs.set('second', { work_order_list: { client: 'Beta', columns: ['description'], group_by: 'none' } });
	await page.goto(listPage);
	await expect(page.getByText('Work orders: 3', { exact: true })).toBeVisible();
	await page.getByRole('button', { name: 'Filters', exact: true }).click();

	async function choose(label: string, value: string) {
		await page.getByRole('combobox', { name: label, exact: true }).click();
		await page.getByRole('option', { name: value, exact: true }).click();
	}
	await page.getByRole('checkbox', { name: 'Hide closed' }).check();
	await choose('Sort by', 'Amount (highest first)');
	await choose('Group by', 'Customer');

	const group = page.getByRole('button', { name: /^Acme Studio.*Work orders: 2/ });
	await expect(group).toContainText('Fixed amounts: €420.00');
	await expect(group).toContainText('Available: 5 hr');
	await expect(page.getByRole('link', { name: 'WO-002' })).toHaveCount(0);
	await group.click();
	await expect(page.getByRole('link', { name: 'WO-001' })).toBeHidden();
	await group.click();
	await expect(page.getByRole('link', { name: 'WO-001' })).toBeVisible();

	await page.getByRole('button', { name: 'Columns', exact: true }).click();
	await page.getByRole('menuitemcheckbox', { name: 'Description' }).click();
	await expect(page.getByText('Delivery 1', { exact: true })).toHaveCount(0);
	await expect.poll(() => fixture.prefs.get('manager')?.work_order_list).toMatchObject({
		sort: 'amount_desc', group_by: 'client', hide_closed: true,
		columns: expect.not.arrayContaining(['description'])
	});
	await page.goto(listPage);
	await expect(group).toBeVisible();
	await expect(page.getByText('Delivery 1', { exact: true })).toHaveCount(0);

	fixture.revokeRates();
	await page.reload();
	await expect(group).toBeVisible();
	await expect(page.getByText(/€|Unbilled/)).toHaveCount(0);
	await page.getByRole('button', { name: 'Columns', exact: true }).click();
	await expect(page.getByRole('menuitemcheckbox', { name: 'Amount' })).toHaveCount(0);
	await expect(page.getByRole('menuitemcheckbox', { name: 'Billing' })).toHaveCount(0);

	fixture.useActor('second');
	await page.goto(listPage);
	await expect(page.getByLabel('Search by customer name')).toHaveValue('Beta');
	await expect(page.getByText('No work orders.', { exact: true })).toBeVisible();
});


test('quick filters count actual overruns independently and Excel uses the same filter', async ({ page }) => {
	const fixture = await mockList(page, [
		order(1, { budget_minutes: 600, consumed_minutes: 660, budget_status: 'over_budget' }),
		order(2, { budget_minutes: 600, consumed_minutes: 480, budget_status: 'attention' }),
		order(3, { budget_minutes: 600, consumed_minutes: 270, planned_minutes: 360, forecast_overrun_minutes: 30, budget_status: 'regular' }),
		order(4, { consumed_minutes: 60, status: 'suspended' })
	]);
	fixture.revokeRates();
	await page.goto(listPage + '?project=p1');
	const filters = page.getByRole('group', { name: 'Quick filters' });
	await expect(filters.getByRole('button', { name: 'All 4', exact: true })).toBeVisible();
	await expect(filters.getByRole('button', { name: 'Active 3', exact: true })).toBeVisible();
	await expect(filters.getByRole('button', { name: 'Needs attention 1', exact: true })).toBeVisible();
	await expect(filters.getByRole('button', { name: 'Over budget 1', exact: true })).toBeVisible();
	await expect(page.getByText('110%', { exact: true })).toBeVisible();
	await expect(page.getByText('45%', { exact: true })).toBeVisible();
	await expect(page.getByText('Forecast overrun: 0.5 hr', { exact: true })).toBeVisible();
	await expect(page.getByRole('listitem').filter({ has: page.getByRole('link', { name: 'WO-004', exact: true }) }).getByRole('progressbar')).toHaveCount(0);

	await filters.getByRole('button', { name: 'Over budget 1', exact: true }).click();
	await expect(page.getByRole('link', { name: 'WO-001' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'WO-003' })).toHaveCount(0);
	await expect(filters.getByRole('button', { name: 'Active 3', exact: true })).toBeVisible();
	const downloadEvent = page.waitForEvent('download');
	await page.getByRole('button', { name: 'Export Excel' }).click();
	expect((await downloadEvent).suggestedFilename()).toBe('work-orders.xlsx');
	expect(fixture.exported()?.get('quick')).toBe('over_budget');
	expect(fixture.exported()?.get('project_id')).toBe('p1');
	expect(fixture.exported()?.has('page')).toBe(false);
	expect(fixture.exported()?.getAll('column')).not.toContain('amount');
});
