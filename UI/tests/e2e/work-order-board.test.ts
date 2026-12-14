import { expect, test } from '@playwright/test';

test('the board distinguishes closed and suspended work orders from unassigned cards', async ({ page }) => {
	const base = '/api/workspaces/studio';
	const now = '2026-06-01T10:00:00Z';
	const workspace = { id: 'studio', slug: 'studio', name: 'Studio', current_user_role: 'member' };
	const team = { id: 'team-one', name: 'Delivery', key: 'DEL', color: '#6366f1', created_at: now };
	const project = { id: 'project-one', name: 'Installation', team_id: team.id, status: 'planned' };
	const status = {
		id: 'todo-one', team_id: team.id, name: 'Todo', slug: 'todo',
		category: 'unstarted', position: 0, is_default: true
	};
	const titles = ['Closed delivery', 'Suspended support', 'Future improvement'];
	const issues = titles.map((title, i) => ({
		id: 'card-' + i, team_id: team.id, project_id: project.id, identifier: 'DEL-' + (i + 1),
		title, status_id: status.id, status: 'todo', priority: 2, sort_order: i * 1000, created_at: now, updated_at: now
	}));
	const indicators = [
		{
			card_id: issues[0].id,
			work_order: { id: 'work-one', code: 'COM-1', client_id: 'acme', client_name: 'Acme', status: 'closed' }
		},
		{
			card_id: issues[1].id,
			work_order: { id: 'work-two', code: 'COM-2', client_id: 'globex', client_name: 'Globex', status: 'suspended' }
		},
		{ card_id: issues[2].id, work_order: null }
	];

	await page.routeWebSocket('**/ws', () => {});
	await page.route('**/api/**', (route) => {
		const url = new URL(route.request().url());
		const path = url.pathname;
		const json = (data: unknown) => route.fulfill({ json: data });
		if (path === '/api/auth/me') return json({ id: 'person', name: 'Ada', email: 'ada@example.test' });
		if (path === '/api/preferences' || path === '/api/config') return json({});
		if (path === '/api/workspaces') return json([workspace]);
		if (path === base) return json(workspace);
		if (path === base + '/teams') return json([team]);
		if (path === base + '/teams/' + team.id) return json(team);
		if (path.endsWith('/statuses')) return json([status]);
		if (path.endsWith('/projects')) return json([project]);
		if (path === base + '/issues') return json({ data: issues, total_count: issues.length, page: 1, has_more: false });
		if (path === base + '/commercial/cards/work-order-indicators') {
			const ids: string[] = route.request().postDataJSON().card_ids;
			return json(indicators.filter(({ card_id }) => ids.includes(card_id)));
		}
		if (path === '/api/notifications') return json({ notifications: [], unread_count: 0 });
		return json([]);
	});

	await page.goto('/studio/teams/' + team.id);
	await page.getByRole('radio', { name: 'Board view', exact: true }).click();
	await expect(page.getByRole('button', { name: /Closed delivery.*COM-1.*Closed/ })).toBeVisible();
	await expect(page.getByRole('button', { name: /Suspended support.*COM-2.*Suspended/ })).toBeVisible();
	await expect(page.getByRole('button', { name: /Future improvement.*No work order/ })).toBeVisible();

	async function choose(filter: string, value: string) {
		await page.getByRole('combobox', { name: filter, exact: true }).click();
		await page.getByRole('option', { name: value, exact: true }).click();
	}
	await choose('Filter by work order status', 'No work order');
	await expect(page.getByText('Future improvement', { exact: true })).toBeVisible();
	await expect(page.getByText('Closed delivery', { exact: true })).toHaveCount(0);
	await expect(page.getByText('Suspended support', { exact: true })).toHaveCount(0);

	await choose('Filter by work order status', 'Closed');
	await expect(page.getByText('Closed delivery', { exact: true })).toBeVisible();
	await expect(page.getByText('Future improvement', { exact: true })).toHaveCount(0);
	await choose('Filter by work order status', 'Suspended');
	await expect(page.getByText('Suspended support', { exact: true })).toBeVisible();
	await expect(page.getByText('Closed delivery', { exact: true })).toHaveCount(0);

	await choose('Filter by work order status', 'All statuses');
	await choose('Filter by customer', 'Acme');
	await expect(page.getByText('Closed delivery', { exact: true })).toBeVisible();
	await expect(page.getByText('Suspended support', { exact: true })).toHaveCount(0);
	await choose('Filter by customer', 'All customers');
	await choose('Filter by work order', 'COM-2');
	await expect(page.getByText('Suspended support', { exact: true })).toBeVisible();
	await expect(page.getByText('Closed delivery', { exact: true })).toHaveCount(0);
});
