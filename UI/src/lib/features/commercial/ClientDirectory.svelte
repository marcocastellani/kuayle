<script lang="ts">
	import { onMount } from 'svelte';
	import { Input } from '$lib/components/ui/input';
	import { Button } from '$lib/components/ui/button';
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

<div class="space-y-4 border-t p-4">
	{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
	{#if loading}<p role="status">{m['common.loading']()}</p>{:else}
		<h3 class="font-medium">{m['clients.divisions']()}</h3>
		<ul class="space-y-2">
			{#each divisions as item (item.id)}
				<li class="flex flex-wrap items-center justify-between gap-2">
					<div>
						<p>{item.name}</p>
						<p class="text-sm text-muted-foreground">{item.description}</p>
					</div>
					{#if writable}<Button
							variant="outline"
							disabled={pending}
							onclick={() => {
								division = { ...item };
							}}>{m['clients.edit']()} {item.name}</Button
						>{/if}
				</li>
			{/each}
		</ul>
		{#if writable}
			<form
				class="grid gap-2 sm:grid-cols-2"
				onsubmit={(e) => {
					e.preventDefault();
					submitDivision();
				}}
			>
				<div class="grid gap-1">
					<label for="division-name">{m['commercial.division']()}</label><Input
						id="division-name"
						bind:value={division.name}
						required
						maxlength={200}
					/>
				</div>
				<div class="grid gap-1">
					<label for="division-description">{m['commercial.description']()}</label><Input
						id="division-description"
						bind:value={division.description}
						maxlength={4000}
					/>
				</div>
				<Button class="justify-self-start" type="submit" disabled={pending}
					>{division.id ? m['clients.save']() : m['clients.add_division']()}</Button
				>
			</form>
		{/if}
		<h3 class="font-medium">{m['clients.contacts']()}</h3>
		<ul class="space-y-2">
			{#each contacts as item (item.id)}
				<li class="flex flex-wrap items-center justify-between gap-2">
					<div class="min-w-0 break-words">
						<p>{item.first_name} {item.last_name}</p>
						<p class="text-sm text-muted-foreground">
							{[item.role, divisions.find((entry) => entry.id === item.division_id)?.name, item.email, item.phone]
								.filter(Boolean)
								.join(' · ')}
						</p>
					</div>
					{#if writable}<Button
							variant="outline"
							disabled={pending}
							onclick={() => {
								contact = { ...item };
								contactDivision = item.division_id ?? 'none';
							}}>{m['clients.edit']()} {item.first_name} {item.last_name}</Button
						>{/if}
				</li>
			{/each}
		</ul>
		{#if writable}
			<form
				class="grid gap-2 sm:grid-cols-2"
				onsubmit={(e) => {
					e.preventDefault();
					submitContact();
				}}
			>
				<div class="grid gap-1">
					<label for="contact-first">{m['clients.first']()}</label><Input
						id="contact-first"
						bind:value={contact.first_name}
						required
						maxlength={200}
					/>
				</div>
				<div class="grid gap-1">
					<label for="contact-last">{m['clients.last']()}</label><Input
						id="contact-last"
						bind:value={contact.last_name}
						required
						maxlength={200}
					/>
				</div>
				<div class="grid gap-1">
					<label for="contact-role">{m['clients.role']()}</label><Input
						id="contact-role"
						bind:value={contact.role}
						maxlength={200}
					/>
				</div>
				<div class="grid gap-1">
					<label for="contact-email">{m['clients.email']()}</label><Input
						id="contact-email"
						type="email"
						bind:value={contact.email}
						maxlength={254}
					/>
				</div>
				<div class="grid gap-1">
					<label for="contact-phone">{m['clients.phone']()}</label><Input
						id="contact-phone"
						type="tel"
						bind:value={contact.phone}
						maxlength={100}
					/>
				</div>
				<div class="grid gap-1">
					<label for="contact-division">{m['commercial.division']()}</label>
					<SelectField
						id="contact-division"
						bind:value={contactDivision}
						options={[
							{ value: 'none', label: m['commercial.none']() },
							...divisions.map((item) => ({ value: item.id, label: item.name }))
						]}
					/>
				</div>
				<Button class="justify-self-start" type="submit" disabled={pending}
					>{contact.id ? m['clients.save']() : m['clients.add_contact']()}</Button
				>
			</form>
		{/if}
	{/if}
</div>
