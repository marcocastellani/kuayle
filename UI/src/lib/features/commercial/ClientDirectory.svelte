<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { Input } from '$lib/components/ui/input';
	import { Button } from '$lib/components/ui/button';
	import * as Collapsible from '$lib/components/ui/collapsible';
	import { Building2, ChevronDown, Plus, UserRound, UsersRound } from '@lucide/svelte';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import {
		listDivisions,
		listContacts,
		saveDivision,
		saveContact,
		type Division,
		type Contact
	} from '$lib/api/clients';
	import { m } from '$lib/features/i18n/messages';

	let { slug, clientId, writable }: { slug: string; clientId: string; writable: boolean } = $props();

	let divisions = $state<Division[]>([]);
	let contacts = $state<Contact[]>([]);
	let loading = $state(true);
	let pending = $state(false);
	let error = $state('');
	let editor = $state<'division' | 'contact' | null>(null);
	let firstField = $state<HTMLInputElement | null>(null);
	let returnTo: HTMLElement | null = null;
	let addContactButton = $state<HTMLButtonElement | null>(null);
	let detailsOpen = $state(false);
	const editorBusy = $derived(pending || editor !== null);
	const blankDivision = () => ({ id: '', name: '', description: '' });
	const blankContact = () => ({
		id: '',
		division_id: null,
		first_name: '',
		last_name: '',
		role: '',
		email: '',
		phone: ''
	});
	let division = $state<Division>(blankDivision());
	let contact = $state<Contact>(blankContact());
	let contactDivision = $state('none');

	const byDivision = $derived.by(() => {
		const groups = new Map<string | null, Contact[]>([[null, []]]);
		for (const item of divisions) groups.set(item.id, []);
		for (const item of contacts) {
			(groups.get(item.division_id) ?? groups.get(null))?.push(item);
		}
		return groups;
	});
	const unassigned = $derived(byDivision.get(null) ?? []);

	onMount(async () => {
		try {
			[divisions, contacts] = await Promise.all([listDivisions(slug, clientId), listContacts(slug, clientId)]);
		} catch {
			error = m['clients.load_error']();
		} finally {
			loading = false;
		}
	});

	async function openEditor(kind: 'division' | 'contact', trigger: HTMLElement, item?: Division | Contact) {
		if (editorBusy) return;
		error = '';
		returnTo = trigger;
		if (kind === 'division') {
			division = item && 'description' in item ? { ...item } : blankDivision();
		} else {
			contact = item && 'first_name' in item ? { ...item } : blankContact();
			contactDivision = contact.division_id ?? 'none';
			detailsOpen = !!(contact.role || contact.email || contact.phone);
		}
		editor = kind;
		await tick();
		firstField?.focus();
	}

	async function closeEditor() {
		const trigger = returnTo;
		editor = null;
		returnTo = null;
		error = '';
		await tick();
		(trigger?.isConnected ? trigger : addContactButton)?.focus();
	}

	async function save(action: () => Promise<void>) {
		if (pending) return;
		pending = true;
		error = '';
		try {
			await action();
			void closeEditor();
		} catch {
			error = m['clients.save_error']();
		} finally {
			pending = false;
		}
	}

	function submitDivision() {
		void save(async () => {
			const item = await saveDivision(slug, clientId, division);
			divisions = division.id
				? divisions.map((existing) => (existing.id === item.id ? item : existing))
				: [...divisions, item];
			division = blankDivision();
		});
	}

	function submitContact() {
		void save(async () => {
			const item = await saveContact(slug, clientId, {
				...contact,
				division_id: contactDivision === 'none' ? null : contactDivision
			});
			contacts = contact.id
				? contacts.map((existing) => (existing.id === item.id ? item : existing))
				: [...contacts, item];
			contact = blankContact();
			contactDivision = 'none';
		});
	}
</script>

{#snippet contactRows(items: Contact[])}
	<ul class="divide-y divide-border">
		{#each items as item (item.id)}
			{@const details = [item.role, item.email, item.phone].filter(Boolean).join(' · ')}
			<li class="flex items-start gap-3 py-2.5">
				<UserRound class="mt-1 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
				<div class="min-w-0 flex-1 wrap-anywhere">
					<p class="text-sm font-medium">{item.first_name} {item.last_name}</p>
					{#if details}<p class="mt-0.5 text-sm text-muted-foreground">{details}</p>{/if}
				</div>
				{#if writable}
					<Button
						type="button"
						variant="ghost"
						size="sm"
						disabled={editorBusy}
						aria-label={`${m['clients.edit']()} ${item.first_name} ${item.last_name}`}
						onclick={(event) => openEditor('contact', event.currentTarget, item)}
					>
						{m['clients.edit']()}
					</Button>
				{/if}
			</li>
		{/each}
	</ul>
{/snippet}

<div class="space-y-5 border-t bg-muted/20 p-4 sm:p-5">
	{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
	{#if loading}
		<p role="status">{m['common.loading']()}</p>
	{:else}
		<div class="space-y-3">
			<p class="max-w-prose text-sm text-muted-foreground">{m['clients.directory_guide']()}</p>
			{#if writable}
				<div class="flex flex-wrap gap-2">
					<Button
						type="button"
						variant="outline"
						disabled={editorBusy}
						onclick={(event) => openEditor('division', event.currentTarget)}
					>
						<Plus size={16} aria-hidden="true" />{m['clients.add_division']()}
					</Button>
					<Button
						type="button"
						variant="outline"
						disabled={editorBusy}
						bind:ref={addContactButton}
						onclick={(event) => openEditor('contact', event.currentTarget)}
					>
						<Plus size={16} aria-hidden="true" />{m['clients.add_contact']()}
					</Button>
				</div>
			{/if}
		</div>

		{#if writable && editor === 'division'}
			<form
				class="grid gap-3 rounded-md border p-3 sm:grid-cols-2"
				onsubmit={(e) => {
					e.preventDefault();
					submitDivision();
				}}
			>
				<div class="grid gap-1">
					<label for="division-name">{m['commercial.division']()}</label>
					<Input
						id="division-name"
						bind:ref={firstField}
						bind:value={division.name}
						required
						maxlength={200}
						disabled={pending}
					/>
				</div>
				<div class="grid gap-1">
					<label for="division-description">{m['commercial.description']()}</label>
					<Input id="division-description" bind:value={division.description} maxlength={4000} disabled={pending} />
				</div>
				<div class="flex flex-wrap gap-2 sm:col-span-2">
					<Button type="submit" disabled={pending || !division.name.trim()}>{m['clients.save']()}</Button>
					<Button type="button" variant="outline" disabled={pending} onclick={closeEditor}
						>{m['common.cancel']()}</Button
					>
				</div>
			</form>
		{/if}
		{#if writable && editor === 'contact'}
			<form
				class="grid gap-3 rounded-md border p-3 sm:grid-cols-2"
				onsubmit={(e) => {
					e.preventDefault();
					submitContact();
				}}
			>
				<div class="grid gap-1">
					<label for="contact-first">{m['clients.first']()}</label>
					<Input
						id="contact-first"
						bind:ref={firstField}
						bind:value={contact.first_name}
						required
						maxlength={200}
						disabled={pending}
					/>
				</div>
				<div class="grid gap-1">
					<label for="contact-last">{m['clients.last']()}</label>
					<Input id="contact-last" bind:value={contact.last_name} required maxlength={200} disabled={pending} />
				</div>
				{#if divisions.length}
					<div class="grid gap-1 sm:col-span-2">
						<label for="contact-division">{m['commercial.division']()}</label>
						<SelectField
							id="contact-division"
							bind:value={contactDivision}
							disabled={pending}
							options={[
								{ value: 'none', label: m['commercial.none']() },
								...divisions.map((item) => ({ value: item.id, label: item.name }))
							]}
						/>
					</div>
				{/if}
				<Collapsible.Root bind:open={detailsOpen} class="border-t sm:col-span-2">
					<Collapsible.Trigger
						class="flex min-h-11 w-full items-center justify-between gap-3 rounded-md py-2 text-left text-sm font-medium focus-visible:outline-2 focus-visible:outline-ring [&[data-state=open]>svg]:rotate-180"
					>
						{m['commercial.optional_details']()}
						<ChevronDown class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
					</Collapsible.Trigger>
					<Collapsible.Content class="grid gap-3 pb-2 sm:grid-cols-2">
						<div class="grid gap-1 sm:col-span-2">
							<label for="contact-role">{m['clients.role']()}</label>
							<Input id="contact-role" bind:value={contact.role} maxlength={200} disabled={pending} />
						</div>
						<div class="grid gap-1">
							<label for="contact-email">{m['clients.email']()}</label>
							<Input id="contact-email" type="email" bind:value={contact.email} maxlength={254} disabled={pending} />
						</div>
						<div class="grid gap-1">
							<label for="contact-phone">{m['clients.phone']()}</label>
							<Input id="contact-phone" type="tel" bind:value={contact.phone} maxlength={100} disabled={pending} />
						</div>
					</Collapsible.Content>
				</Collapsible.Root>
				<div class="flex flex-wrap gap-2 sm:col-span-2">
					<Button type="submit" disabled={pending || !contact.first_name.trim() || !contact.last_name.trim()}
						>{m['clients.save']()}</Button
					>
					<Button type="button" variant="outline" disabled={pending} onclick={closeEditor}
						>{m['common.cancel']()}</Button
					>
				</div>
			</form>
		{/if}
		<section class="space-y-3" aria-labelledby="directory-divisions">
			<h3 id="directory-divisions" class="text-sm font-semibold">{m['clients.divisions']()}</h3>
			{#if divisions.length}
				<div class="space-y-3">
					{#each divisions as item (item.id)}
						{@const people = byDivision.get(item.id) ?? []}
						<article
							aria-labelledby={`directory-division-${item.id}`}
							class="overflow-hidden rounded-lg border border-border"
						>
							<div class="flex items-start gap-3 bg-muted px-3 py-3 sm:px-4">
								<Building2 class="mt-0.5 size-5 shrink-0 text-muted-foreground" aria-hidden="true" />
								<div class="min-w-0 flex-1 wrap-anywhere">
									<h4 id={`directory-division-${item.id}`} class="font-semibold">{item.name}</h4>
									{#if item.description}<p class="mt-0.5 text-sm text-muted-foreground">{item.description}</p>{/if}
								</div>
								{#if writable}
									<Button
										type="button"
										variant="ghost"
										size="sm"
										disabled={editorBusy}
										aria-label={`${m['clients.edit']()} ${item.name}`}
										onclick={(event) => openEditor('division', event.currentTarget, item)}
									>
										{m['clients.edit']()}
									</Button>
								{/if}
							</div>
							<div class="border-t bg-background px-3 pt-2.5 sm:px-4">
								<h5 class="text-sm font-medium text-muted-foreground">{m['clients.contacts']()}</h5>
								{#if people.length}
									{@render contactRows(people)}
								{:else}
									<p class="pb-3 pt-1 text-sm text-muted-foreground">{m['clients.no_contacts']()}</p>
								{/if}
							</div>
						</article>
					{/each}
				</div>
			{:else if !error}
				<p class="text-sm text-muted-foreground">{m['clients.no_divisions']()}</p>
			{/if}
		</section>
		{#if unassigned.length || (!contacts.length && !error)}
			<section class="space-y-2 border-t pt-4" aria-labelledby="directory-unassigned">
				<h3 id="directory-unassigned" class="flex items-center gap-2 text-sm font-semibold">
					<UsersRound class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
					{m['clients.unassigned_contacts']()}
				</h3>
				{#if unassigned.length}
					{@render contactRows(unassigned)}
				{:else}
					<p class="text-sm text-muted-foreground">{m['clients.no_contacts']()}</p>
				{/if}
			</section>
		{/if}
	{/if}
</div>
