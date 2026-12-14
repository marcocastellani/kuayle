import { expect, test, type Page } from '@playwright/test';

const root = '/api/workspaces/studio';
const workOrdersPath = root + '/commercial/work-orders';
const workspace = { id: 'studio', slug: 'studio', name: 'Studio', current_user_role: 'member' };

type OrderStatus = 'draft' | 'active' | 'suspended' | 'closed';

async function mockLifecycle(page: Page, mayManage: boolean, initialStatus: OrderStatus) {
	let exists = true;
	const order = {
		id: 'one',
		project_id: 'p1',
		client_id: 'acme',
		client_name: 'Acme',
		code: 'LIFE-01',
		description: 'Lifecycle fixture',
		model: 'fixed',
		budget_minutes: null,
		starts_on: null,
		due_on: null,
		status: initialStatus,
		can_edit: false,
		can_manage_status: mayManage
	};
	const history: {
		previous_status: OrderStatus;
		status: OrderStatus;
		actor_id: string;
		actor_name: string;
		changed_at: string;
	}[] = [];
	await page.routeWebSocket('**/ws', () => {});
	await page.route('**/api/**', async (route) => {
		const request = route.request();
		const path = new URL(request.url()).pathname;
		const json = (data: unknown, status = 200) => route.fulfill({ json: data, status });
		if (path === '/api/auth/me')
			return json({ id: 'pm', name: 'Ada Rossi', email: 'ada@example.test' });
		if (path === '/api/workspaces') return json([workspace]);
		if (path === root) return json(workspace);
		if (path === root + '/projects') return json([{ id: 'p1', name: 'Delivery', status: 'planned' }]);
		if (path === root + '/commercial/access') return json({ rates_write: false });
		if (path === workOrdersPath) return json(exists ? [order] : []);
		if (path === workOrdersPath + '/one/status-history') return json(history);
		if (path === workOrdersPath + '/one/status' && request.method() === 'PATCH') {
			if (!mayManage) return json({ error: { code: 'FORBIDDEN' } }, 403);
			const status: OrderStatus = request.postDataJSON().status;
			history.push({
				previous_status: order.status,
				status,
				actor_id: 'pm',
				actor_name: 'Ada Rossi',
				changed_at: '2026-06-01T10:00:00Z'
			});
			order.status = status;
			return json(order);
		}
		if (path === workOrdersPath + '/one' && request.method() === 'DELETE') {
			if (!mayManage || order.status !== 'draft')
				return json({ error: { code: 'WORK_ORDER_HAS_MOVEMENTS' } }, 409);
			exists = false;
			return route.fulfill({ status: 204 });
		}
		if (path === '/api/notifications') return json({ notifications: [], unread_count: 0 });
		if (path === '/api/config' || path === '/api/preferences') return json({});
		return json([]);
	});
}

async function openLifecycle(page: Page) {
	await page.goto('/studio/projects');
	await page.getByRole('link', { name: 'Work orders', exact: true }).click();
	await expect(page.getByText('LIFE-01', { exact: true })).toBeVisible();
	await page.getByRole('button', { name: 'Lifecycle for LIFE-01' }).click();
	return page.getByRole('dialog', { name: 'Work order lifecycle' });
}

test('the project manager closes and reopens a work order and sees each transition', async ({ page }) => {
	await mockLifecycle(page, true, 'active');
	const dialog = await openLifecycle(page);

	await dialog.getByRole('button', { name: 'Suspend work order' }).click();
	await expect(dialog.getByText('Active → Suspended', { exact: true })).toBeVisible();
	await dialog.getByRole('button', { name: 'Close work order', exact: true }).click();
	await expect(dialog.getByText('Suspended → Closed', { exact: true })).toBeVisible();
	await expect(dialog.getByRole('button', { name: 'Delete draft' })).toHaveCount(0);
	await dialog.getByRole('button', { name: 'Reopen work order' }).click();
	await expect(dialog.getByText('Closed → Active', { exact: true })).toBeVisible();
	await expect(dialog.getByText('Ada Rossi', { exact: false })).toHaveCount(3);

	await page.keyboard.press('Escape');
	await expect(page.getByText('Active', { exact: true })).toBeVisible();
});

test('a writable draft requires confirmation before deletion', async ({ page }) => {
	await mockLifecycle(page, true, 'draft');
	const dialog = await openLifecycle(page);
	await dialog.getByRole('button', { name: 'Delete draft' }).click();
	const confirm = page.getByRole('alertdialog', { name: 'Delete draft' });
	await confirm.getByRole('button', { name: 'Cancel' }).click();
	await expect(dialog.getByRole('button', { name: 'Activate work order' })).toBeVisible();
	await dialog.getByRole('button', { name: 'Delete draft' }).click();
	await confirm.getByRole('button', { name: 'Confirm deletion' }).click();
	await expect(dialog).toHaveCount(0);
	await expect(page.getByText('LIFE-01', { exact: true })).toHaveCount(0);
});

test('a collaborator can consult lifecycle history without changing the state', async ({ page }) => {
	await mockLifecycle(page, false, 'closed');
	const dialog = await openLifecycle(page);
	await expect(dialog.getByText('No status changes yet.')).toBeVisible();
	await expect(dialog.getByRole('button', { name: 'Reopen work order' })).toHaveCount(0);
	await expect(dialog.getByRole('button', { name: 'Delete draft' })).toHaveCount(0);
});
