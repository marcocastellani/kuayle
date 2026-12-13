<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { Input } from '$lib/components/ui/input';
	import { Button } from '$lib/components/ui/button';
	import * as Collapsible from '$lib/components/ui/collapsible';
	import { ChevronDown, Plus } from '@lucide/svelte';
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
		trigger?.focus();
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

<div class="space-y-6 border-t p-4 sm:p-5">
	{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
	{#if loading}
		<p role="status">{m['common.loading']()}</p>
	{:else}
		<section class="space-y-3">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<h3 class="font-medium">{m['clients.divisions']()}</h3>
				{#if writable}
					<Button
						type="button"
						variant="outline"
						disabled={editorBusy}
						onclick={(event) => openEditor('division', event.currentTarget)}
					>
						<Plus size={16} aria-hidden="true" />{m['clients.add_division']()}
					</Button>
				{/if}
			</div>
			{#if divisions.length}
				<ul class="divide-y rounded-md border">
					{#each divisions as item (item.id)}
						<li class="flex flex-wrap items-center justify-between gap-2 px-3 py-2">
							<div class="min-w-0 break-words">
								<p>{item.name}</p>
								{#if item.description}<p class="text-sm text-muted-foreground">{item.description}</p>{/if}
							</div>
							{#if writable}
								<Button
									type="button"
									variant="ghost"
									disabled={editorBusy}
									aria-label={`${m['clients.edit']()} ${item.name}`}
									onclick={(event) => openEditor('division', event.currentTarget, item)}
								>
									{m['clients.edit']()}
								</Button>
							{/if}
						</li>
					{/each}
				</ul>
			{:else if editor !== 'division' && !error}
				<p class="text-sm text-muted-foreground">{m['clients.no_divisions']()}</p>
			{/if}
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
		</section>
		<section class="space-y-3 border-t pt-4">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<h3 class="font-medium">{m['clients.contacts']()}</h3>
				{#if writable}
					<Button
						type="button"
						variant="outline"
						disabled={editorBusy}
						onclick={(event) => openEditor('contact', event.currentTarget)}
					>
						<Plus size={16} aria-hidden="true" />{m['clients.add_contact']()}
					</Button>
				{/if}
			</div>
			{#if contacts.length}
				<ul class="divide-y rounded-md border">
					{#each contacts as item (item.id)}
						{@const details = [
							item.role,
							divisions.find((entry) => entry.id === item.division_id)?.name,
							item.email,
							item.phone
						]
							.filter(Boolean)
							.join(' · ')}
						<li class="flex flex-wrap items-center justify-between gap-2 px-3 py-2">
							<div class="min-w-0 break-words">
								<p>{item.first_name} {item.last_name}</p>
								{#if details}<p class="text-sm text-muted-foreground">{details}</p>{/if}
							</div>
							{#if writable}
								<Button
									type="button"
									variant="ghost"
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
			{:else if editor !== 'contact' && !error}
				<p class="text-sm text-muted-foreground">{m['clients.no_contacts']()}</p>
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
		</section>
	{/if}
</div>
