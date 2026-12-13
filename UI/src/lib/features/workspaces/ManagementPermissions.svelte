<script lang="ts">
	import { onMount } from 'svelte';
	import { Check } from '@lucide/svelte';
	import { listProjects } from '$lib/api/projects';
	import { listTeams } from '$lib/api/teams';
	import {
		managementHistory,
		setManagementProfile,
		type ManagementGrant,
		type ManagementChange,
		type WorkspaceRole
	} from '$lib/api/workspace-roles';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import * as Tabs from '$lib/components/ui/tabs';
	import { m, getLocale } from '$lib/features/i18n/messages';
	import { getErrorMessage } from '$lib/features/toast/toast';
	import type { WorkspaceMember } from '$lib/types/workspace';
	import type { Project } from '$lib/types/project';
	import type { Team } from '$lib/types/team';
	import { roleName } from './role-name';

	let {
		slug,
		member,
		members,
		roles,
		onclose
	}: {
		slug: string;
		member: WorkspaceMember;
		members: WorkspaceMember[];
		roles: WorkspaceRole[];
		onclose: () => void;
	} = $props();

	const workspaceProfiles = [
		'timesheets',
		'personnel',
		'commercial',
		'send',
		'confirm',
		'backoffice',
		'direction'
	] as const;
	const projectProfiles = ['pm', 'account'] as const;
	let projects = $state<Project[]>([]);
	let teams = $state<Team[]>([]);
	let project = $state('');
	let changes = $state<ManagementChange[]>([]);
	let loading = $state(true);
	let failed = $state(false);
	let busy = $state(false);
	let error = $state('');
	const guest = $derived(member.role === 'guest');
	const dates = $derived(new Intl.DateTimeFormat(getLocale(), { dateStyle: 'medium', timeStyle: 'short' }));

	function profileName(profile: ManagementGrant['profile']) {
		return m[`settings.management.${profile}`]();
	}

	function assignment(key: string | null) {
		return key ? roleName(key, roles.find((r) => r.key === key)?.name) : m['settings.roles.inherit']();
	}

	async function memberHistory() {
		const history = await managementHistory(slug);
		// The API returns events in insertion order. The latest event for
		// each profile and project determines its current assignment.
		return history.filter((event) => event.user_id === member.user_id).reverse();
	}

	async function load() {
		loading = true;
		failed = false;
		try {
			[projects, teams, changes] = await Promise.all([listProjects(slug), listTeams(slug), memberHistory()]);
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});

	async function change(grant: ManagementGrant, enabled: boolean) {
		if (busy || guest) return;
		busy = true;
		error = '';
		try {
			await setManagementProfile(slug, grant, enabled);
			try {
				changes = await memberHistory();
			} catch {
				failed = true;
			}
		} catch (err) {
			error = getErrorMessage(err, m['settings.members.failed_update_role']());
		} finally {
			busy = false;
		}
	}
</script>

{#snippet row(grant: ManagementGrant)}
	{@const active = changes.find((c) => c.profile === grant.profile && c.project_id === grant.project_id)?.granted}
	{@const title = profileName(grant.profile)}
	{@const action = active ? m['settings.tokens.cli_revoke']() : m['bulkActions.assignee.assign']()}
	<li class="flex items-center justify-between gap-3 py-1.5">
		<span class="flex min-w-0 items-center gap-2">
			{#if active}<Check class="size-4 shrink-0 text-primary" aria-hidden="true" />{/if}
			<span>
				{title}
				{#if grant.profile === 'direction' || grant.profile === 'backoffice'}
					<span class="block text-xs text-muted-foreground">{profileName('send')} · {profileName('confirm')}</span>
				{:else if grant.project_id}
					<span class="block text-xs text-muted-foreground">{profileName('send')}</span>
				{/if}
			</span>
		</span>
		<Button
			variant={active ? 'secondary' : 'outline'}
			size="sm"
			class="shrink-0"
			aria-label={action + ' ' + title}
			disabled={busy}
			onclick={() => change(grant, !active)}>{action}</Button
		>
	</li>
{/snippet}

<Dialog.Root
	open
	onOpenChange={(open) => {
		if (!open && !busy) onclose();
	}}
>
	<Dialog.Content
		class="settings-dialog settings-page top-[5dvh] flex max-h-[90dvh] flex-col overflow-hidden sm:max-w-lg"
		showCloseButton={!busy}
		interactOutsideBehavior={busy ? 'ignore' : 'close'}
		escapeKeydownBehavior={busy ? 'ignore' : 'close'}
	>
		<Dialog.Header class="pr-7">
			<Dialog.Title>{m['settings.management.title']()}</Dialog.Title>
			<Dialog.Description>{member.name || member.email} · {roleName(member.role, member.role_name)}</Dialog.Description>
		</Dialog.Header>
		{#if loading}
			<p role="status">{m['common.loading']()}</p>
		{:else if failed}
			<p role="alert">{m['settings.roles.load_failed']()}</p>
			<Button variant="outline" onclick={load}>{m['settings.tokens.retry']()}</Button>
		{:else}
			<Tabs.Root value={guest ? 'history' : 'permissions'} class="min-h-0">
				<Tabs.List class="mobile-touch-targets w-full shrink-0 max-md:min-h-[52px] pointer-coarse:min-h-[52px]">
					<Tabs.Trigger value="permissions" disabled={guest}>{m['settings.tokens.permissions']()}</Tabs.Trigger>
					<Tabs.Trigger value="history">{m['settings.backups.history']()}</Tabs.Trigger>
				</Tabs.List>
				<Tabs.Content value="permissions" class="min-h-0 overflow-y-auto p-1" aria-busy={busy}>
					<p class="mb-3 text-xs text-muted-foreground">{m['settings.management.hint']()}</p>
					<h3 class="font-semibold">{m['settings.nav.workspace']()}</h3>
					<ul class="divide-y">
						{#each workspaceProfiles as profile}
							{@render row({ user_id: member.user_id, profile, project_id: null })}
						{/each}
					</ul>
					<div
						class="mt-3 flex items-center justify-between gap-3 [&_[data-slot=select-trigger]]:max-w-[65%] [&_[data-slot=select-value]]:block [&_[data-slot=select-value]]:truncate"
					>
						<label class="font-semibold" for="management-project">{m['issue.project']()}</label>
						{#if projects.length}
							<SelectField
								id="management-project"
								disabled={busy}
								bind:value={project}
								placeholder={m['issue.project']()}
								options={projects.map((p) => ({ value: p.id, label: p.name }))}
							/>
						{:else}
							<span class="text-muted-foreground">{m['projects.no_projects']()}</span>
						{/if}
					</div>
					{#if project}
						<ul class="divide-y">
							{#each projectProfiles as profile}
								{@render row({ user_id: member.user_id, profile, project_id: project })}
							{/each}
						</ul>
					{/if}
				</Tabs.Content>
				<Tabs.Content value="history" class="min-h-0 overflow-y-auto p-1">
					<ol class="divide-y">
						{#each changes as event}
							{@const actor = members.find((person) => person.user_id === event.actor_id)}
							<li class="space-y-1 py-3">
								{#if event.profile !== null}
									<p class="font-medium">
										{profileName(event.profile)} · {event.granted
											? m['versions.added']()
											: m['invite.links.status.revoked']()}
									</p>
									{#if event.project_id}<p>
											{projects.find((p) => p.id === event.project_id)?.name ?? event.project_id}
										</p>{/if}
								{:else}
									<p class="font-medium">{teams.find((t) => t.id === event.team_id)?.name ?? event.team_id}</p>
									<p>{assignment(event.previous_role)} → {assignment(event.next_role)}</p>
								{/if}
								<p class="text-xs text-muted-foreground">
									{actor?.name || actor?.email || event.actor_id || m['settings.nav.system']()} ·
									<time datetime={event.changed_at}>{dates.format(new Date(event.changed_at))}</time>
								</p>
							</li>
						{:else}
							<li class="py-4 text-center text-muted-foreground">{m['wiki.history_empty']()}</li>
						{/each}
					</ol>
				</Tabs.Content>
			</Tabs.Root>
		{/if}
		{#if error}<p role="alert" class="text-destructive">{error}</p>{/if}
	</Dialog.Content>
</Dialog.Root>
