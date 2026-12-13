import { expect, test, type Page } from '@playwright/test';

const base = '/api/workspaces/studio';
const member = { user_id: 'ann', name: 'Ann Rivera', email: 'ann@example.test', role: 'member' };
const owner = { id: 'lee', name: 'Lee Chan', email: 'lee@example.test' };
const groups = [
	{
		area: 'issues',
		permissions: [
			{ code: 'issues:read', hint: 'Read visible issues and their history.' },
			{ code: 'issue:update', hint: 'Edit issues and change their status.' }
		]
	},
	{ area: 'wiki', permissions: [{ code: 'wiki:read', hint: 'Read visible wiki pages.' }] }
];

async function mockRoles(page: Page, currentRole = 'owner') {
	const workspace = {
		id: 'studio',
		slug: 'studio',
		name: 'Studio',
		owner_id: owner.id,
		current_user_role: currentRole
	};
	const roles = ['owner', 'admin', 'member', 'guest'].map((key) => ({
		key,
		name: key[0].toUpperCase() + key.slice(1),
		description: '',
		permissions: key === 'guest' ? ['issues:read'] : groups.flatMap((g) => g.permissions.map((p) => p.code)),
		member_count: Number(['member', 'owner'].includes(key)),
		team_assignments: 0
	}));
	let assigned = member.role;
	let override = '';
	let rejectFirstSave = true;
	const writes: { method: string; path: string; body: any }[] = [];
	await page.routeWebSocket('**/ws', () => {});
	await page.route(
		(url) => url.pathname.startsWith('/api/'),
		async (route) => {
			const req = route.request();
			const path = new URL(req.url()).pathname;
			const method = req.method();
			const json = (data: unknown) => route.fulfill({ json: data });
			if (method !== 'GET') writes.push({ method, path, body: req.postDataJSON() });
			if (path === '/api/auth/me') return json(owner);
			if (path === '/api/workspaces') return json([workspace]);
			if (path === base) return json(workspace);
			if (path === '/api/notifications') return json({ notifications: [], unread_count: 0 });
			if (path === base + '/teams') return json([{ id: 'eng', name: 'Engineering', key: 'ENG' }]);
			if (path === base + '/members')
				return json([
					{ ...owner, user_id: owner.id, role: 'owner' },
					{ ...member, role: assigned }
				]);
			if (path === base + '/roles/permissions') return json(groups);
			if (path === base + '/roles' && method === 'GET')
				return json(
					roles.map((r) => ({
						...r,
						member_count: Number(r.key === assigned || r.key === 'owner'),
						team_assignments: Number(r.key === override)
					}))
				);
			if (path === base + '/members/ann/team-roles') return json(override ? [{ team_id: 'eng', role: override }] : []);
			if (path === base + '/members/ann/team-roles/eng') {
				override = method === 'DELETE' ? '' : req.postDataJSON().role;
				return route.fulfill({ status: 204 });
			}
			if (path === base + '/members/ann' && method === 'PATCH') {
				assigned = req.postDataJSON().role;
				return json({ status: 'updated' });
			}
			if (path === base + '/roles' && method === 'POST') {
				if (rejectFirstSave) {
					rejectFirstSave = false;
					return route.fulfill({ status: 409, json: { error: { message: 'Role name already exists' } } });
				}
				const role = { ...req.postDataJSON(), key: 'triage', member_count: 0, team_assignments: 0 };
				roles.push(role);
				return json(role);
			}
			if (path === base + '/roles/triage') {
				const index = roles.findIndex((r) => r.key === 'triage');
				if (method === 'DELETE') {
					roles.splice(index, 1);
					return route.fulfill({ status: 204 });
				}
				Object.assign(roles[index], req.postDataJSON());
				return json(roles[index]);
			}
			if (path === '/api/preferences' || path === '/api/config') return json({});
			return json([]);
		}
	);
	return writes;
}

for (const width of [390, 1280]) {
	test(`owner manages a role and team override at ${width}px`, async ({ page }, testInfo) => {
		const writes = await mockRoles(page);
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/studio/settings/members');
		const roles = page.getByRole('table', { name: 'Roles' });
		await expect(roles).toBeVisible();
		await expect(roles.getByRole('row', { name: /Owner/ }).getByRole('button')).toHaveCount(0);
		await page.getByRole('button', { name: 'Create role' }).click();
		const dialog = page.getByRole('dialog');
		await expect(dialog.getByText(/treat this member as a Guest/)).toBeVisible();
		await dialog.getByLabel('Name', { exact: true }).fill('Triage');
		await dialog.getByLabel('Template').click();
		await page.getByRole('option', { name: 'Guest', exact: true }).click();
		await expect(dialog.getByRole('checkbox', { name: 'issues:read', exact: true })).toBeChecked();
		const update = dialog.getByRole('checkbox', { name: 'issue:update', exact: true });
		await update.focus();
		await update.press('Space');
		await expect(update).toBeChecked();
		await expect(update).toHaveAccessibleDescription('Edit issues and change their status.');
		await dialog.getByLabel('Description', { exact: true }).fill('Review incoming issues.');
		await page.screenshot({ path: testInfo.outputPath(`role-editor-${width}.png`), animations: 'disabled' });
		await dialog.getByRole('button', { name: 'Save', exact: true }).click();
		await expect(dialog.getByRole('alert')).toContainText('Role name already exists');
		await dialog.getByRole('button', { name: 'Save', exact: true }).click();
		const row = roles.getByRole('row', { name: /Triage/ });
		await expect(row).toBeVisible();
		expect(
			writes
				.filter((w) => w.method === 'POST')
				.at(-1)
				?.body.permissions.sort()
		).toEqual(['issue:update', 'issues:read']);
		const assignment = page.getByRole('combobox', { name: 'Role Ann Rivera' });
		await assignment.click();
		await page.getByRole('option', { name: 'Triage', exact: true }).click();
		await expect(row.getByRole('cell').nth(1)).toHaveText('1');
		await row.getByRole('button', { name: 'Edit' }).click();
		await expect(dialog.getByRole('button', { name: 'Delete' })).toBeDisabled();
		await dialog.getByLabel('Name', { exact: true }).fill('Triage lead');
		await dialog.getByRole('button', { name: 'Save', exact: true }).click();
		await expect(assignment).toHaveText('Triage lead');
		await page.getByRole('button', { name: 'Team roles Ann Rivera' }).click();
		await expect(
			dialog.getByText(/A Guest override can block project, label, view and wiki edits in other teams/)
		).toBeVisible();
		await expect(dialog.getByText(/assign agents.*imports, SSO or SCIM/)).toBeVisible();
		const team = dialog.getByRole('combobox', { name: 'Engineering' });
		await team.click();
		await page.getByRole('option', { name: 'Guest', exact: true }).click();
		await expect(team).toHaveText('Guest');
		await page.screenshot({ path: testInfo.outputPath(`team-roles-${width}.png`), animations: 'disabled' });
		await team.click();
		await page.getByRole('option', { name: 'Use workspace role' }).click();
		await expect(team).toHaveText('Use workspace role');
		await dialog.press('Escape');
		await page.screenshot({ path: testInfo.outputPath(`roles-${width}.png`), animations: 'disabled' });
		await assignment.click();
		await page.getByRole('option', { name: 'Member', exact: true }).click();
		await row.getByRole('button', { name: 'Edit' }).click();
		await dialog.getByRole('button', { name: 'Delete', exact: true }).click();
		await expect(row).toHaveCount(0);
		expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
	});
}

test('members have no role administration controls', async ({ page }) => {
	await mockRoles(page, 'member');
	await page.goto('/studio/settings/members');
	await expect(page.getByText(member.email, { exact: true })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Create role' })).toHaveCount(0);
	await expect(page.getByRole('button', { name: /Team roles/ })).toHaveCount(0);
	await expect(page.getByRole('button', { name: /Management permissions/ })).toHaveCount(0);
	await expect(page.getByRole('combobox', { name: 'Role Ann Rivera' })).toHaveCount(0);
});

test('permission loading can be retried without losing the draft or granting default permissions', async ({ page }) => {
	await mockRoles(page);
	await page.route('**/roles/permissions', (route) => route.fulfill({ status: 503, json: {} }), { times: 1 });
	await page.goto('/studio/settings/members');
	await page.getByRole('button', { name: 'Create role' }).click();
	const dialog = page.getByRole('dialog');
	const name = 'T'.repeat(100);
	await dialog.getByLabel('Name', { exact: true }).fill(name);
	await expect(dialog.getByRole('button', { name: 'Save', exact: true })).toBeDisabled();
	await dialog.getByRole('button', { name: 'Retry' }).click();
	await expect(dialog.getByRole('checkbox', { checked: true })).toHaveCount(0);
	await expect(dialog.getByLabel('Name', { exact: true })).toHaveValue(name);
	const save = dialog.getByRole('button', { name: 'Save', exact: true });
	await save.click();
	await expect(dialog.getByRole('alert')).toBeVisible();
	await save.click();
	await expect(page.getByRole('row', { name: new RegExp(name) })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Create role' })).toBeFocused();
});

test('team role dialog keeps its controls reachable after retry and with long team names', async ({ page }) => {
	await mockRoles(page);
	await page.setViewportSize({ width: 390, height: 640 });
	await page.goto('/studio/settings/members');
	const trigger = page.getByRole('button', { name: 'Team roles Ann Rivera' });
	await expect(trigger).toBeEnabled();
	const teamsPath = '**/api/workspaces/studio/teams';
	await page.route(teamsPath, (route) => route.fulfill({ json: [] }));
	await page.route('**/members/ann/team-roles', (route) => route.fulfill({ status: 503, json: {} }), { times: 1 });
	await trigger.click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByRole('alert')).toBeVisible();
	await dialog.getByRole('button', { name: 'Retry' }).click();
	await expect(dialog.getByText('No team', { exact: true })).toBeVisible();
	await dialog.press('Escape');
	await expect(trigger).toBeFocused();

	const teams = Array.from({ length: 12 }, (_, i) => ({ id: 'team-' + i, name: 'Engineering'.repeat(8) + i }));
	await page.route(teamsPath, (route) => route.fulfill({ json: teams }));
	await trigger.press('Enter');
	await expect(
		dialog.getByText(/A Guest override can block project, label, view and wiki edits in other teams/)
	).toBeInViewport();
	const lastTeam = dialog.getByRole('combobox').last();
	await lastTeam.focus();
	await expect(lastTeam).toBeInViewport();
	expect(await dialog.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true);
	await lastTeam.press('Tab');
	const focused = page.locator(':focus');
	await expect(focused).toHaveAccessibleName('Close');
	await expect(focused).toBeInViewport();
	await focused.press('Enter');
	await expect(trigger).toBeFocused();
});

for (const width of [390, 1280]) {
	test(`management permissions are scoped and audited at ${width}px`, async ({ page }, testInfo) => {
		await mockRoles(page);
		const history: object[] = [];
		let fail = true;
		await page.route('**/studio/projects', (route) =>
			route.fulfill({
				json: [
					{ id: 'a', name: 'Alpha' },
					{ id: 'b', name: 'Beta' }
				]
			})
		);
		await page.route('**/management/history', (route) => route.fulfill({ json: history }));
		await page.route('**/members/ann/management/**', (route) => {
			if (fail) {
				fail = false;
				return route.fulfill({ status: 403, json: { error: { message: 'Access denied' } } });
			}
			const url = new URL(route.request().url());
			history.push({
				user_id: 'ann',
				actor_id: 'lee',
				changed_at: '2026-03-11T12:30:00Z',
				profile: url.pathname.split('/').pop(),
				project_id: url.searchParams.get('project_id'),
				granted: route.request().method() === 'PUT',
				team_id: null
			});
			return route.fulfill({ status: 204 });
		});
		await page.setViewportSize({ width, height: 800 });
		await page.goto('/studio/settings/members');
		const trigger = page.getByRole('button', { name: 'Management permissions Ann Rivera' });
		await expect(trigger).toBeVisible();
		await trigger.press('Enter');
		const dialog = page.getByRole('dialog');
		const send = dialog.getByRole('button', { name: 'Assign Send billing requests' });
		await send.press('Enter');
		await expect(dialog.getByRole('alert')).toContainText('Access denied');
		await send.click();
		await expect(dialog.getByRole('button', { name: 'Revoke Send billing requests' })).toBeVisible();
		await expect(dialog.getByRole('button', { name: 'Assign Confirm billing' })).toBeVisible();
		const project = dialog.getByRole('combobox', { name: 'Project', exact: true });
		await project.click();
		await page.getByRole('option', { name: 'Alpha' }).click();
		const pm = dialog.getByRole('button', { name: 'Assign Project manager' });
		await pm.click();
		await expect(dialog.getByRole('button', { name: 'Revoke Project manager' })).toBeVisible();
		await page.screenshot({ path: testInfo.outputPath('permissions.png'), animations: 'disabled' });
		expect(await dialog.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true);
		await project.click();
		await page.getByRole('option', { name: 'Beta' }).click();
		await expect(pm).toBeVisible();
		await dialog.getByRole('button', { name: 'Revoke Send billing requests' }).click();
		await expect(send).toBeVisible();
		expect(history).toMatchObject([
			{ profile: 'send', granted: true, project_id: null },
			{ profile: 'pm', granted: true, project_id: 'a' },
			{ profile: 'send', granted: false, project_id: null }
		]);
		await dialog.getByRole('tab', { name: 'History' }).click();
		await expect(dialog.getByText(/Alpha/)).toBeVisible();
		await expect(dialog.getByText(/Lee Chan/)).toHaveCount(3);
		await dialog.press('Escape');
		await expect(trigger).toBeFocused();
	});
}

test('owner can retry loading permissions and review only the selected member in Italian', async ({
	page
}, testInfo) => {
	await mockRoles(page);
	await page.addInitScript(() => localStorage.setItem('PARAGLIDE_LOCALE', 'it'));
	await page.setViewportSize({ width: 1280, height: 900 });
	await page.route('**/studio/projects', (route) => route.fulfill({ json: [{ id: 'a', name: 'Portale clienti' }] }));
	const common = { actor_id: 'lee', changed_at: '2026-03-11T12:30:00Z', granted: true, team_id: null };
	await page.route('**/management/history', (route) =>
		route.fulfill({
			json: [
				{ ...common, user_id: 'lee', profile: 'personnel', project_id: null },
				{ ...common, user_id: 'ann', profile: 'timesheets', project_id: null },
				{ ...common, user_id: 'ann', profile: 'pm', project_id: 'a' },
				{
					...common,
					user_id: 'ann',
					profile: null,
					project_id: null,
					team_id: 'eng',
					previous_role: null,
					next_role: 'guest',
					granted: null
				}
			]
		})
	);
	await page.route('**/management/history', (route) => route.fulfill({ status: 503, json: {} }), { times: 1 });
	await page.goto('/studio/settings/members');
	await page.getByRole('button', { name: 'Permessi gestionali Ann Rivera' }).click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByRole('alert')).toBeVisible();
	await dialog.getByRole('button', { name: 'Riprova' }).click();
	await expect(dialog.getByRole('button', { name: 'Assegna Costi del personale' })).toBeVisible();
	await dialog.getByRole('combobox', { name: 'Progetto' }).click();
	await page.getByRole('option', { name: 'Portale clienti' }).click();
	await expect(dialog.getByRole('button', { name: 'Revoca Responsabile di progetto' })).toBeVisible();
	await dialog.screenshot({ path: testInfo.outputPath('permessi.png'), animations: 'disabled' });
	await dialog.getByRole('tab', { name: 'Cronologia' }).click();
	await expect(dialog.getByRole('listitem')).toHaveCount(3);
	await expect(dialog.getByRole('listitem').first()).toContainText('Engineering');
	await expect(dialog.getByRole('tabpanel', { name: 'Cronologia' }).getByText(/Costi del personale/)).toHaveCount(0);
	await dialog.screenshot({ path: testInfo.outputPath('cronologia.png'), animations: 'disabled' });
});

test('guests have read-only history and no assignment actions', async ({ page }) => {
	await mockRoles(page);
	await page.route('**/studio/members', (route) => route.fulfill({ json: [{ ...member, role: 'guest' }] }));
	await page.goto('/studio/settings/members');
	await page.getByRole('button', { name: 'Management permissions Ann Rivera' }).click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByRole('tab', { name: 'Permissions' })).toBeDisabled();
	await expect(dialog.getByText('No changes recorded yet.')).toBeVisible();
	await expect(dialog.getByRole('button', { name: /Assign|Revoke/ })).toHaveCount(0);
});

test('billing rights included in other profiles remain visible after a direct revocation', async ({ page }) => {
	await mockRoles(page);
	const event = {
		actor_id: 'lee',
		user_id: 'ann',
		changed_at: '2026-03-11T12:30:00Z',
		project_id: null,
		team_id: null
	};
	await page.route('**/management/history', (route) =>
		route.fulfill({
			json: [
				{ ...event, profile: 'backoffice', granted: true },
				{ ...event, profile: 'send', granted: true },
				{ ...event, profile: 'send', granted: false }
			]
		})
	);
	await page.goto('/studio/settings/members');
	await page.getByRole('button', { name: 'Management permissions Ann Rivera' }).click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByRole('button', { name: 'Assign Send billing requests' })).toBeVisible();
	const backOffice = dialog.getByRole('listitem').filter({ hasText: 'Back office' });
	await expect(backOffice).toContainText('Send billing requests');
	await expect(backOffice).toContainText('Confirm billing');
});

test('a pending management change keeps the dialog open through Escape and outside clicks', async ({ page }) => {
	await mockRoles(page);
	let release!: () => void;
	const pending = new Promise<void>((resolve) => {
		release = resolve;
	});
	await page.route('**/members/ann/management/send', async (route) => {
		await pending;
		await route.fulfill({ status: 403, json: { error: { message: 'Access denied' } } });
	});
	await page.goto('/studio/settings/members');
	const trigger = page.getByRole('button', { name: 'Management permissions Ann Rivera' });
	await trigger.click();
	const dialog = page.getByRole('dialog');
	const send = dialog.getByRole('button', { name: 'Assign Send billing requests' });
	await send.click();
	try {
		await expect(send).toBeDisabled();
		await page.keyboard.press('Escape');
		await page.mouse.click(4, 4);
		await expect(dialog).toBeVisible();
	} finally {
		release();
	}
	await expect(dialog.getByRole('alert')).toContainText('Access denied');
	await page.keyboard.press('Escape');
	await expect(trigger).toBeFocused();
	await trigger.click();
	await expect(send).toBeEnabled();
});

test('management tabs have touch targets at phone width', async ({ page }) => {
	await mockRoles(page);
	await page.setViewportSize({ width: 390, height: 700 });
	await page.goto('/studio/settings/members');
	await page.getByRole('button', { name: 'Management permissions Ann Rivera' }).click();
	const tab = page.getByRole('tab', { name: 'History' });
	await expect(tab).toBeVisible();
	await expect.poll(async () => (await tab.boundingBox())?.height).toBeGreaterThanOrEqual(44);
});
