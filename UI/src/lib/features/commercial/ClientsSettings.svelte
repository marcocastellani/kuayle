<script lang="ts">
	import { onMount } from 'svelte';
	import { SettingsPageHeader } from '$lib/components/settings';
	import PageTitle from '$lib/components/shared/PageTitle.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Textarea } from '$lib/components/ui/textarea';
	import { listClients, createClient, updateClient, type Client } from '$lib/api/clients';
	import { commercialAccess } from '$lib/api/commercial';
	import { m } from '$lib/features/i18n/messages';
	import ClientDirectory from './ClientDirectory.svelte';
	import ClientWorkOrderHistory from './ClientWorkOrderHistory.svelte';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import { Ellipsis } from '@lucide/svelte';

	let { slug }: { slug: string } = $props();

	let clients = $state<Client[]>([]);
	let name = $state('');
	let expanded = $state('');
	let editor = $state<Client>();
	let editCode = $state('');
	let editVat = $state('');
	let editNotes = $state('');
	let loading = $state(true);
	let readable = $state(false);
	let writable = $state(false);
	let pending = $state(false);
	let error = $state('');

	onMount(async () => {
		try {
			const capabilities = await commercialAccess(slug);
			readable = capabilities.clients_read;
			writable = capabilities.clients_write;
			if (readable) clients = await listClients(slug);
		} catch {
			error = m['clients.load_error']();
		} finally {
			loading = false;
		}
	});

	async function save(action: () => Promise<void>) {
		if (pending) return;
		pending = true;
		error = '';
		try {
			await action();
		} catch {
			error = m['clients.save_error']();
		} finally {
			pending = false;
		}
	}

	function add() {
		if (!name.trim()) return;
		void save(async () => {
			clients = [...clients, await createClient(slug, name.trim())];
			name = '';
		});
	}

	async function replace(client: Client) {
		const updated = await updateClient(slug, client);
		clients = clients.map((entry) => (entry.id === updated.id ? updated : entry));
	}

	function edit(client: Client) {
		editor = { ...client };
		editCode = client.code ?? '';
		editVat = client.vat_number ?? '';
		editNotes = client.notes ?? '';
	}

	function submitEdit() {
		if (!editor) return;
		const client = { ...editor, code: editCode || null, vat_number: editVat || null, notes: editNotes || null };
		void save(async () => {
			await replace(client);
			editor = undefined;
		});
	}
</script>

<div class="settings-page mx-auto max-w-3xl px-4 py-6 sm:px-8 sm:py-10">
	<SettingsPageHeader title={m['clients.title']()} />
	{#if error}<p role="alert" class="mt-4 text-sm text-destructive">{error}</p>{/if}
	{#if loading}
		<p role="status" class="mt-6">{m['common.loading']()}</p>
	{:else if !readable && !error}
		<p class="mt-6 text-sm text-muted-foreground">{m['commercial.denied']()}</p>
	{:else if readable}
		{#if writable}
			<form
				class="mt-6 flex flex-wrap items-end gap-3"
				onsubmit={(e) => {
					e.preventDefault();
					add();
				}}
			>
				<div class="min-w-0 flex-1">
					<label for="client-name" class="mb-1 block text-sm">{m['clients.name']()}</label>
					<Input id="client-name" bind:value={name} maxlength={200} required />
				</div>
				<Button type="submit" disabled={pending || !name.trim()}>{m['clients.add']()}</Button>
			</form>
		{/if}
		{#if clients.length === 0}
			<p class="mt-6 text-sm text-muted-foreground">{m['clients.empty']()}</p>
		{:else}
			<ul class="mt-6 rounded-lg border">
				{#each clients as client (client.id)}
					<li class="border-b last:border-b-0">
						<div class="flex flex-wrap items-center justify-between gap-3 p-4">
							<div class="min-w-0 break-words">
								<p class="font-semibold">{client.name}</p>
								<p class="text-sm text-muted-foreground">
									{[client.active ? m['clients.active']() : m['clients.archived'](), client.code, client.vat_number]
										.filter(Boolean)
										.join(' · ')}
								</p>
								{#if client.notes}<p class="text-sm">{client.notes}</p>{/if}
							</div>
							<div class="flex flex-wrap gap-2">
								<Button
									variant="plain"
									class="rounded-md border px-3 text-sm hover:bg-muted"
									aria-expanded={expanded === client.id}
									onclick={() => {
										expanded = expanded === client.id ? '' : client.id;
									}}>{m['clients.directory']()}</Button
								>
								{#if writable}
									<DropdownMenu.Root>
										<DropdownMenu.Trigger
											aria-label={`${m['clients.actions_for']()} ${client.name}`}
											disabled={pending}
										>
											{#snippet child({ props })}
												<Button {...props} type="button" size="icon" variant="outline">
													<Ellipsis size={18} aria-hidden="true" />
												</Button>
											{/snippet}
										</DropdownMenu.Trigger>
										<DropdownMenu.Content align="end">
											<DropdownMenu.Item onclick={() => edit(client)}>{m['clients.edit']()}</DropdownMenu.Item>
											<DropdownMenu.Item onclick={() => save(() => replace({ ...client, active: !client.active }))}>
												{client.active ? m['clients.archive']() : m['clients.reactivate']()}
											</DropdownMenu.Item>
										</DropdownMenu.Content>
									</DropdownMenu.Root>
								{/if}
							</div>
						</div>
						{#if editor?.id === client.id}
							<form
								class="grid gap-3 border-t p-4 sm:grid-cols-2"
								onsubmit={(e) => {
									e.preventDefault();
									submitEdit();
								}}
							>
								<div class="grid gap-1">
									<label for="edit-name">{m['clients.name']()}</label><Input
										id="edit-name"
										bind:value={editor.name}
										required
										maxlength={200}
									/>
								</div>
								<div class="grid gap-1">
									<label for="edit-code">{m['clients.code']()}</label><Input
										id="edit-code"
										bind:value={editCode}
										maxlength={200}
									/>
								</div>
								<div class="grid gap-1">
									<label for="edit-vat">{m['clients.vat']()}</label><Input
										id="edit-vat"
										bind:value={editVat}
										maxlength={100}
									/>
								</div>
								<div class="grid gap-1 sm:col-span-2">
									<label for="edit-notes">{m['clients.notes']()}</label><Textarea
										id="edit-notes"
										bind:value={editNotes}
										maxlength={4000}
									/>
								</div>
								<div class="flex gap-2">
									<Button type="submit" disabled={pending}>{m['clients.save']()}</Button>
									<Button
										variant="outline"
										type="button"
										disabled={pending}
										onclick={() => {
											editor = undefined;
										}}>{m['common.cancel']()}</Button
									>
								</div>
							</form>
						{/if}
						{#if expanded === client.id}
							<ClientDirectory {slug} clientId={client.id} {writable} />
							<ClientWorkOrderHistory {slug} clientId={client.id} />
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</div>
<PageTitle parts={[m['clients.title'](), m['settings.title']()]} />
