import { expect, test, type Page } from '@playwright/test';

const base = '/api/workspaces/studio';
const now = '2026-06-01T10:00:00Z';
const workspace = { id: 'studio', slug: 'studio', name: 'Studio', current_user_role: 'member' };
const team = { id: 'team-one', name: 'Delivery', key: 'DEL', color: '#6366f1', created_at: now };
const project = { id: 'project-one', name: 'Installation', team_id: team.id, status: 'planned' };
const status = {
	id: 'todo-one', team_id: team.id, name: 'Todo', slug: 'todo',
	category: 'unstarted', position: 0, is_default: true
};
const issues = ['Assigned card', 'Waiting card', 'Card already moved'].map((title, i) => ({
	id: 'card-' + i, team_id: team.id, project_id: project.id, identifier: 'DEL-' + (i + 1),
	title, status_id: status.id, status: 'todo', priority: 2, sort_order: i * 1000, created_at: now, updated_at: now
}));
const reference = (id: string, code: string) => ({ id, code, client_id: 'acme', client_name: 'Acme', description: code, status: 'active' });
const source = reference('order-source', 'COM-1');
const destination = reference('order-destination', 'COM-2');

type TransferBody = { card_ids: string[]; destination_id: string; mode: string; preview: boolean; confirm_overrun: boolean; reason: string };

async function mockTransfers(page: Page) {
	const requests: TransferBody[] = [];
	let current = source;
	await page.routeWebSocket('**/ws', () => {});
	await page.route('**/api/**', (route) => {
		const request = route.request();
		const url = new URL(request.url());
		const path = url.pathname;
		const json = (data: unknown, status = 200) => route.fulfill({ json: data, status });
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
			return json([{ card_id: 'card-0', work_order: source }, { card_id: 'card-1', work_order: null }]);
		}
		if (path === base + '/issues/DEL-1') return json({ ...issues[0], description: '', labels: [] });
		if (/\/issues\/DEL-1\/(github|forges)$/.test(path)) return json({ pull_requests: [], merge_requests: [], branches: [], commits: [] });
		if (path === base + '/dev-machines') return json({ data: [], total_count: 0, page: 1, has_more: false });
		if (path === base + '/commercial/cards/card-0/work-order') return json({ work_order: current, can_assign: false, can_transfer: true });
		if (path === base + '/commercial/cards/card-0/work-order-transfers') {
			return json([{
				id: 'history-1', card_id: 'card-0', source_id: null, source_code: null, destination_id: source.id,
				destination_code: source.code, mode: 'remaining', transferred_minutes: 0, retained_minutes: 0,
				reason: 'Kick-off', actor_id: 'person', actor_name: 'Ada', changed_at: now
			}]);
		}
		if (path === base + '/commercial/access') {
			expect(url.searchParams.get('project_id')).toBe(project.id);
			return json({ work_assign: true });
		}
		if (path === base + '/commercial/work-orders') {
			expect(url.searchParams.get('project_id')).toBe(project.id);
			return json([source, destination].map((order) => ({ ...order, project_id: project.id, can_edit: false, can_manage_status: false })));
		}
		if (path === base + '/commercial/projects/' + project.id + '/work-order-transfers') {
			const body: TransferBody = request.postDataJSON();
			requests.push(body);
			const unbilled = body.mode === 'unbilled';
			const plan = {
				destination, mode: body.mode, applied: !body.preview,
				cards: [
					{ card_id: 'card-0', identifier: 'DEL-1', title: 'Assigned card', source, transferred_minutes: unbilled ? 480 : 0, retained_minutes: unbilled ? 240 : 720, remaining_minutes: 480 },
					{ card_id: 'card-1', identifier: 'DEL-2', title: 'Waiting card', source: null, transferred_minutes: 0, retained_minutes: 0, remaining_minutes: 300 }
				].filter((card) => body.card_ids.includes(card.card_id)),
				// DEL-3 already sits on the destination: the server skips it.
				skipped: body.card_ids.includes('card-2') ? [{ card_id: 'card-2', identifier: 'DEL-3', title: 'Card already moved' }] : [],
				transferred_minutes: unbilled ? 480 : 0, retained_minutes: unbilled ? 240 : 720, remaining_minutes: 780,
				commitment_minutes: unbilled ? 1260 : 780, available_minutes: 600, overrun_minutes: unbilled ? 660 : 180
			};
			if (!body.preview && !body.confirm_overrun) {
				return json({ error: { code: 'WORK_ORDER_OVERRUN', message: 'overrun' }, plan }, 409);
			}
			if (!body.preview) current = destination;
			return json(plan);
		}
		if (path === '/api/notifications') return json({ notifications: [], unread_count: 0 });
		return json([]);
	});
	return requests;
}

test('selected cards move to another work order only after an explicit choice and overrun confirmation', async ({ page }) => {
	const requests = await mockTransfers(page);
	await page.goto('/studio/teams/' + team.id);
	await page.getByRole('checkbox', { name: 'DEL-1', exact: true }).click();
	await page.getByRole('checkbox', { name: 'DEL-2', exact: true }).click();

	await page.getByRole('button', { name: 'Change work order', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'Change work order' });
	await dialog.getByRole('combobox', { name: 'Destination work order', exact: true }).click();
	await page.getByRole('option', { name: 'COM-2 · COM-2', exact: true }).click();
	const submit = dialog.getByRole('button', { name: 'Transfer', exact: true });
	await expect(submit).toBeDisabled();
	expect(requests).toHaveLength(0);

	await dialog.getByRole('radio', { name: 'Include unbilled hours' }).click();
	const preview = dialog.getByRole('table', { name: 'Transfer preview' });
	await expect(preview.getByRole('row', { name: /DEL-1.*COM-1.*8 hr.*4 hr.*8 hr/ })).toBeVisible();
	await expect(preview.getByRole('row', { name: /DEL-2.*No work order.*5 hr/ })).toBeVisible();
	await expect(dialog.getByRole('alert')).toContainText('11 hr');
	await expect(submit).toBeDisabled();

	await dialog.getByRole('button', { name: 'Cancel', exact: true }).click();
	await expect(dialog).toHaveCount(0);
	expect(requests.every((body) => body.preview)).toBe(true);

	await page.getByRole('button', { name: 'Change work order', exact: true }).click();
	await dialog.getByRole('combobox', { name: 'Destination work order', exact: true }).click();
	await page.getByRole('option', { name: 'COM-2 · COM-2', exact: true }).click();
	await dialog.getByRole('radio', { name: 'Only remaining work' }).click();
	await expect(preview.getByRole('row', { name: /DEL-1.*COM-1.*0 hr.*12 hr.*8 hr/ })).toBeVisible();
	await dialog.getByLabel('Reason (optional)').fill('Next phase');
	await dialog.getByRole('checkbox', { name: /Confirm the overrun of 3 hr/ }).click();
	await submit.click();
	await expect(dialog).toHaveCount(0);

	const applied = requests.filter((body) => !body.preview);
	expect(applied).toEqual([{
		card_ids: ['card-0', 'card-1'], destination_id: destination.id, mode: 'remaining',
		preview: false, confirm_overrun: true, reason: 'Next phase'
	}]);
});

test('a card moves from its current work order, which it does not offer as a destination', async ({ page }) => {
	const requests = await mockTransfers(page);
	await page.goto('/studio/issue/DEL-1');
	const section = page.getByRole('region', { name: 'Work order' });
	await expect(section.getByRole('link', { name: 'COM-1', exact: true })).toBeVisible();
	const history = section.getByRole('list', { name: 'Work order changes' });
	await expect(history.getByRole('listitem')).toContainText(['No work order → COM-1']);
	await expect(history.getByRole('listitem')).toContainText(['Kick-off']);

	await section.getByRole('button', { name: 'Change work order', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'Change work order' });
	await dialog.getByRole('combobox', { name: 'Destination work order', exact: true }).click();
	await expect(page.getByRole('option')).toHaveText(['COM-2 · COM-2']);
	await page.getByRole('option', { name: 'COM-2 · COM-2', exact: true }).click();
	await dialog.getByRole('radio', { name: 'Only remaining work' }).click();
	await dialog.getByRole('checkbox', { name: /Confirm the overrun/ }).click();
	await dialog.getByRole('button', { name: 'Transfer', exact: true }).click();
	await expect(dialog).toHaveCount(0);
	await expect(section.getByRole('link', { name: 'COM-2', exact: true })).toBeVisible();
	expect(requests.filter((body) => !body.preview).map((body) => body.card_ids)).toEqual([['card-0']]);
});

test('cards already on the destination are listed as skipped and the others still move', async ({ page }) => {
	const requests = await mockTransfers(page);
	await page.goto('/studio/teams/' + team.id);
	await page.getByRole('checkbox', { name: 'DEL-2', exact: true }).click();
	await page.getByRole('checkbox', { name: 'DEL-3', exact: true }).click();

	await page.getByRole('button', { name: 'Change work order', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'Change work order' });
	await dialog.getByRole('combobox', { name: 'Destination work order', exact: true }).click();
	await page.getByRole('option', { name: 'COM-2 · COM-2', exact: true }).click();
	await dialog.getByRole('radio', { name: 'Only remaining work' }).click();

	const preview = dialog.getByRole('table', { name: 'Transfer preview' });
	await expect(preview.getByRole('row', { name: /DEL-2.*No work order.*5 hr/ })).toBeVisible();
	await expect(preview.getByRole('row', { name: /DEL-3/ })).toHaveCount(0);
	const skipped = dialog.getByRole('status');
	await expect(skipped).toContainText('Already on COM-2 and skipped: 1');
	await expect(skipped.getByRole('listitem')).toHaveText(['DEL-3 Card already moved']);

	await dialog.getByRole('checkbox', { name: /Confirm the overrun/ }).click();
	await dialog.getByRole('button', { name: 'Transfer', exact: true }).click();
	await expect(dialog).toHaveCount(0);
	await expect(page.getByText('Cards moved to COM-2. Already there and skipped: 1.')).toBeVisible();
	expect(requests.filter((body) => !body.preview).map((body) => body.card_ids)).toEqual([['card-1', 'card-2']]);
});
