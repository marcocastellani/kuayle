<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { SettingsPageHeader, SettingsSection } from '$lib/components/settings';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import PageTitle from '$lib/components/shared/PageTitle.svelte';
	import { m, getLocale } from '$lib/features/i18n/messages';
	import { listClients, listDivisions, listContacts, type Client, type Division, type Contact } from '$lib/api/clients';
	import { listProjects } from '$lib/api/projects';
	import type { Project } from '$lib/types/project';
	import {
		addOffer,
		commercialAccess,
		getTerms,
		linkAgreement,
		listOffers,
		recordChange,
		type ChangeInput,
		type CommercialAccess,
		type Offer,
		type Terms
	} from '$lib/api/commercial';
	import OfferDocuments from './OfferDocuments.svelte';
	import * as Collapsible from '$lib/components/ui/collapsible';
	import { ChevronDown } from '@lucide/svelte';

	let { slug }: { slug: string } = $props();

	let access = $state<CommercialAccess>();
	let projectAccess = $state<CommercialAccess>();
	let clients = $state<Client[]>([]);
	let offers = $state<Offer[]>([]);
	let projectOffers = $state<Offer[]>([]);
	let pendingChange: { payload: string; id: string } | undefined;
	let projects = $state<Project[]>([]);
	let divisions = $state<Division[]>([]);
	let contacts = $state<Contact[]>([]);
	let clientId = $state('');
	let offerId = $state('');
	let documentOfferId = $state('');
	let projectId = $state('');
	let projectCustomer = $state('');
	let projectCode = $state('');
	let projectAccepted = $state('');
	let projectPO = $state('');
	let terms = $state<Terms>();
	let loading = $state(true);
	let projectLoading = $state(false);
	let error = $state('');
	let pending = $state(false);
	let changeOpen = $state(false);
	let agreementHeading = $state<HTMLHeadingElement>();

	let code = $state('');
	let acceptedOn = $state('');
	let purchaseOrder = $state('');
	let model = $state<'fixed' | 'hourly'>('fixed');
	let amount = $state('');
	let budget = $state<number | undefined>();
	let divisionId = $state('none');
	let primaryContactId = $state('none');
	let otherContactIds = $state<string[]>([]);
	let approvedOn = $state('');
	let reference = $state('');
	let description = $state('');
	let amountDelta = $state('');
	let minutesDelta = $state<number | undefined>();
	let newRate = $state('');
	let effectiveOn = $state('');

	const activeClients = $derived(clients.filter((client) => client.active));
	const chosenOffer = $derived(projectOffers.find((offer) => offer.id === offerId));
	const visibleClient = $derived(offerId === 'new' ? projectCustomer : chosenOffer?.client_id);
	function offerLabel(offer: Offer) {
		const name = clients.find((client) => client.id === offer.client_id)?.name;
		return name ? `${offer.code} · ${name}` : `${offer.code} · ${offer.accepted_on}`;
	}
	const contactOptions = $derived(
		contacts.map((contact) => ({
			value: contact.id,
			label: `${contact.first_name} ${contact.last_name}`
		}))
	);
	const formats = $derived(new Intl.NumberFormat(getLocale(), { style: 'currency', currency: 'EUR' }));

	onMount(() => {
		void load();
	});

	async function load() {
		try {
			const capabilities = await commercialAccess(slug);
			access = capabilities;
			[projects, clients, offers] = await Promise.all([
				listProjects(slug).catch((err) => {
					if (err?.status === 403) return [];
					throw err;
				}),
				capabilities.clients_read ? listClients(slug) : Promise.resolve([]),
				capabilities.offers_read ? listOffers(slug) : Promise.resolve([])
			]);
		} catch {
			error = m['commercial.load_error']();
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const selected = projectId;
		let current = true;
		terms = undefined;
		projectAccess = undefined;
		projectOffers = [];
		offerId = '';
		changeOpen = false;
		model = 'fixed';
		amount = '';
		budget = undefined;
		projectCustomer = '';
		projectCode = '';
		projectAccepted = '';
		projectPO = '';
		projectLoading = !!selected;
		if (selected) {
			void commercialAccess(slug, selected)
				.then(async (capabilities) => {
					if (!current) return;
					projectAccess = capabilities;
					if (capabilities.offers_write && capabilities.rates_write) {
						const available = await listOffers(slug, selected);
						if (!current) return;
						projectOffers = available;
						if (!available.length && activeClients.length) offerId = 'new';
						if (activeClients.length === 1) projectCustomer = activeClients[0].id;
					}
					if (capabilities.rates_read) {
						const result = await getTerms(slug, selected);
						if (current) terms = result;
					}
				})
				.catch((err) => {
					if (current && err?.status !== 404) error = m['commercial.load_error']();
				})
				.finally(() => {
					if (current) projectLoading = false;
				});
		}
		return () => {
			current = false;
		};
	});

	$effect(() => {
		const client = visibleClient;
		let current = true;
		divisions = [];
		contacts = [];
		divisionId = 'none';
		primaryContactId = 'none';
		otherContactIds = [];
		if (client && access?.clients_read) {
			void Promise.all([listDivisions(slug, client), listContacts(slug, client)])
				.then(([nextDivisions, nextContacts]) => {
					if (current) {
						divisions = nextDivisions;
						contacts = nextContacts;
					}
				})
				.catch(() => {
					if (current) error = m['commercial.load_error']();
				});
		}
		return () => {
			current = false;
		};
	});

	async function save(action: () => Promise<void>) {
		if (pending) return;
		pending = true;
		error = '';
		try {
			await action();
		} catch {
			error = m['commercial.save_error']();
		} finally {
			pending = false;
		}
	}

	function cents(value: string) {
		const match = /^(-?)([0-9]{1,9})(?:[.,]([0-9]{1,2}))?$/.exec(value.trim());
		if (!match) throw new Error('Invalid amount');
		return (match[1] ? -1 : 1) * (Number(match[2]) * 100 + Number((match[3] ?? '').padEnd(2, '0')));
	}

	function saveOffer() {
		void save(async () => {
			const offer = await addOffer(slug, {
				client_id: clientId,
				code,
				accepted_on: acceptedOn,
				purchase_order: purchaseOrder
			});
			offers = [offer, ...offers];
			documentOfferId = offer.id;
			code = '';
			purchaseOrder = '';
		});
	}

	function saveAgreement() {
		const project = projectId;
		void save(async () => {
			await linkAgreement(slug, project, {
				...(offerId === 'new'
					? {
							new_offer: {
								client_id: projectCustomer,
								code: projectCode,
								accepted_on: projectAccepted,
								purchase_order: projectPO
							}
						}
					: { offer_id: offerId }),
				model,
				amount_cents: cents(amount),
				budget_minutes: budget ?? null,
				division_id: divisionId === 'none' ? null : divisionId,
				primary_contact_id: primaryContactId === 'none' ? null : primaryContactId,
				other_contact_ids: otherContactIds.filter((id) => id !== primaryContactId)
			});
			terms = await getTerms(slug, project);
			if (access?.offers_read && !offers.some((offer) => offer.id === terms?.offer.id)) {
				offers = [terms.offer, ...offers];
			}
			await tick();
			agreementHeading?.focus();
		});
	}

	function saveChange() {
		const project = projectId;
		void save(async () => {
			const change: ChangeInput = {
				approved_on: approvedOn,
				reference,
				description,
				amount_delta_cents: terms?.model === 'fixed' && amountDelta ? cents(amountDelta) : 0,
				minutes_delta: minutesDelta ?? 0,
				...(terms?.model === 'hourly' && newRate ? { rate_cents: cents(newRate), effective_on: effectiveOn } : {})
			};
			const payload = JSON.stringify([project, change]);
			if (pendingChange?.payload !== payload) pendingChange = { payload, id: crypto.randomUUID() };
			await recordChange(slug, project, { ...change, request_id: pendingChange.id });
			pendingChange = undefined;
			reference = '';
			description = '';
			amountDelta = '';
			minutesDelta = undefined;
			newRate = '';
			effectiveOn = '';
			try {
				terms = await getTerms(slug, project);
			} catch {
				error = m['commercial.load_error']();
			}
		});
	}
</script>

<div class="settings-page mx-auto max-w-3xl space-y-6 px-4 py-6 sm:px-8 sm:py-10">
	<SettingsPageHeader title={m['commercial.title']()} />
	{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
	{#if loading}<p role="status">{m['common.loading']()}</p>{/if}

	{#if access && projects.length}
		<SettingsSection title={m['commercial.agreements']()}>
			<div class="grid gap-2 [&>[role=combobox]]:w-full">
				<label for="commercial-project">{m['commercial.project']()}</label>
				<SelectField
					id="commercial-project"
					placeholder={m['commercial.choose_project']()}
					bind:value={projectId}
					disabled={pending}
					options={projects.map((project) => ({ value: project.id, label: project.name }))}
				/>
			</div>
			{#if projectLoading}
				<p role="status" class="mt-4">{m['common.loading']()}</p>
			{:else if projectId && !projectAccess?.rates_read}
				<p class="mt-4 text-sm text-muted-foreground">{m['commercial.denied']()}</p>
			{:else if terms}
				<div class="mt-5 space-y-3">
					<h3 bind:this={agreementHeading} tabindex="-1" class="font-medium">{m['commercial.current']()}</h3>
					<p class="break-words">{terms.offer.code} · {m[`commercial.${terms.model}`]()}</p>
					<dl class="grid gap-2 text-sm sm:grid-cols-2">
						<div>
							<dt>{m['commercial.original']()}</dt>
							<dd>{formats.format(terms.amount_cents / 100)}</dd>
						</div>
						<div>
							<dt>{m['commercial.current_amount']()}</dt>
							<dd>{formats.format(terms.current_amount_cents / 100)}</dd>
						</div>
						<div>
							<dt>{m['commercial.original_budget']()}</dt>
							<dd>{terms.budget_minutes ?? '—'}</dd>
						</div>
						<div>
							<dt>{m['commercial.budget']()}</dt>
							<dd>{terms.current_budget_minutes ?? '—'}</dd>
						</div>
					</dl>
					{#if projectAccess?.offers_read}
						<section class="space-y-3 border-t pt-4" aria-labelledby="agreement-documents">
							<h4 id="agreement-documents" class="font-medium">{m['commercial.document_offer']()}</h4>
							{#key projectId}<OfferDocuments
									{slug}
									offerId={terms.offer_id}
									{projectId}
									writable={projectAccess.offers_write}
								/>{/key}
						</section>
					{/if}
					{#if terms.changes.length}
						<h4 class="font-medium">{m['commercial.history']()}</h4>
						<ul class="space-y-2">
							{#each terms.changes as change}
								<li class="break-words rounded-md border p-3 text-sm">
									<p class="font-medium">{change.approved_on} · {change.reference}</p>
									<p>{change.description}</p>
									{#if change.amount_delta_cents}<p>{formats.format(change.amount_delta_cents / 100)}</p>{/if}
									{#if change.rate_cents}<p>{formats.format(change.rate_cents / 100)} · {change.effective_on}</p>{/if}
									{#if change.minutes_delta}<p>{m['commercial.minutes_delta']()} · {change.minutes_delta}</p>{/if}
								</li>
							{/each}
						</ul>
					{/if}
				</div>
				{#if projectAccess?.rates_write}
					<Collapsible.Root bind:open={changeOpen} class="mt-4 border-t pt-3">
						<Collapsible.Trigger
							class="flex min-h-11 w-full items-center justify-between gap-3 rounded-md py-2 text-left text-sm font-medium focus-visible:outline-2 focus-visible:outline-ring [&[data-state=open]>svg]:rotate-180"
						>
							{m['commercial.add_change']()}
							<ChevronDown class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
						</Collapsible.Trigger>
						<Collapsible.Content>
							<form
								class="mt-5 grid gap-3 sm:grid-cols-2"
								onsubmit={(e) => {
									e.preventDefault();
									saveChange();
								}}
							>
								<div class="grid gap-1">
									<label for="change-date">{m['commercial.approved']()}</label><Input
										id="change-date"
										type="date"
										bind:value={approvedOn}
										required
									/>
								</div>
								<div class="grid gap-1">
									<label for="change-ref">{m['commercial.reference']()}</label><Input
										id="change-ref"
										bind:value={reference}
										required
										maxlength={200}
									/>
								</div>
								<div class="grid gap-1 sm:col-span-2">
									<label for="change-description">{m['commercial.description']()}</label><Input
										id="change-description"
										bind:value={description}
										required
										maxlength={4000}
									/>
								</div>
								{#if terms.model === 'fixed'}
									<div class="grid gap-1">
										<label for="change-amount">{m['commercial.amount_delta']()}</label><Input
											id="change-amount"
											inputmode="decimal"
											bind:value={amountDelta}
										/>
									</div>
								{:else}
									<div class="grid gap-1">
										<label for="change-rate">{m['commercial.new_rate']()}</label><Input
											id="change-rate"
											inputmode="decimal"
											bind:value={newRate}
										/>
									</div>
									<div class="grid gap-1">
										<label for="change-effective">{m['commercial.effective']()}</label><Input
											id="change-effective"
											type="date"
											bind:value={effectiveOn}
											required={!!newRate}
										/>
									</div>
								{/if}
								{#if terms.budget_minutes != null}
									<div class="grid gap-1">
										<label for="change-minutes">{m['commercial.minutes_delta']()}</label><Input
											id="change-minutes"
											type="number"
											step={1}
											bind:value={minutesDelta}
										/>
									</div>
								{/if}
								<Button type="submit" class="justify-self-start" disabled={pending}
									>{m['commercial.add_change']()}</Button
								>
							</form>
						</Collapsible.Content>
					</Collapsible.Root>
				{/if}
			{:else if projectId && projectAccess?.rates_write && projectAccess.offers_write && (projectOffers.length || clients.some((client) => client.active))}
				<form
					class="mt-5 grid gap-3 sm:grid-cols-2"
					onsubmit={(e) => {
						e.preventDefault();
						saveAgreement();
					}}
				>
					<div class="grid gap-1">
						<label for="agreement-offer">{m['commercial.accepted_offer']()}</label><SelectField
							id="agreement-offer"
							placeholder={m['commercial.choose_offer']()}
							bind:value={offerId}
							options={[
								...projectOffers.map((offer) => ({ value: offer.id, label: offerLabel(offer) })),
								...(clients.some((client) => client.active)
									? [{ value: 'new', label: m['commercial.new_offer']() }]
									: [])
							]}
						/>
					</div>
					{#if offerId === 'new'}
						<fieldset class="grid gap-3 sm:col-span-2 sm:grid-cols-2">
							<legend class="pb-2">{m['commercial.add_offer']()}</legend>
							<div class="grid gap-1">
								<label for="project-customer">{m['commercial.customer']()}</label>
								<SelectField
									id="project-customer"
									placeholder={m['commercial.choose_customer']()}
									bind:value={projectCustomer}
									options={clients
										.filter((client) => client.active)
										.map((client) => ({ value: client.id, label: client.name }))}
								/>
							</div>
							<div class="grid gap-1">
								<label for="project-code">{m['commercial.code']()}</label><Input
									id="project-code"
									bind:value={projectCode}
									required
									maxlength={200}
								/>
							</div>
							<div class="grid gap-1">
								<label for="project-accepted">{m['commercial.accepted']()}</label><Input
									id="project-accepted"
									type="date"
									bind:value={projectAccepted}
									required
								/>
							</div>
						</fieldset>
					{/if}
					{#if offerId}
						<div class="grid gap-1">
							<label for="agreement-model">{m['commercial.model']()}</label><SelectField
								id="agreement-model"
								bind:value={model}
								options={[
									{ value: 'fixed', label: m['commercial.fixed']() },
									{ value: 'hourly', label: m['commercial.hourly']() }
								]}
							/>
						</div>
						<div class="grid gap-1">
							<label for="agreement-amount"
								>{model === 'fixed' ? m['commercial.agreed_price']() : m['commercial.hourly_rate']()}</label
							><Input id="agreement-amount" inputmode="decimal" bind:value={amount} required />
						</div>
						<Collapsible.Root class="sm:col-span-2 border-t">
							<Collapsible.Trigger
								class="flex min-h-11 w-full items-center justify-between gap-3 rounded-md py-2 text-left text-sm font-medium focus-visible:outline-2 focus-visible:outline-ring [&[data-state=open]>svg]:rotate-180"
							>
								{m['commercial.optional_details']()}
								<ChevronDown class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
							</Collapsible.Trigger>
							<Collapsible.Content class="grid gap-3 pb-3 sm:grid-cols-2">
								<div class="grid gap-1">
									<label for="agreement-budget">{m['commercial.budget']()}</label><Input
										id="agreement-budget"
										type="number"
										min={0}
										step={1}
										bind:value={budget}
									/>
								</div>
								{#if offerId === 'new'}
									<div class="grid gap-1">
										<label for="project-po">{m['commercial.po']()}</label><Input
											id="project-po"
											bind:value={projectPO}
											maxlength={200}
										/>
									</div>
								{/if}
								{#if divisions.length}
									<div class="grid gap-1">
										<label for="agreement-division">{m['commercial.division']()}</label><SelectField
											id="agreement-division"
											bind:value={divisionId}
											options={[
												{ value: 'none', label: m['commercial.none']() },
												...divisions.map((division) => ({ value: division.id, label: division.name }))
											]}
										/>
									</div>
								{/if}
								{#if contacts.length}
									<div class="grid gap-1">
										<label for="agreement-contact">{m['commercial.primary_contact']()}</label><SelectField
											id="agreement-contact"
											bind:value={primaryContactId}
											options={[{ value: 'none', label: m['commercial.none']() }, ...contactOptions]}
										/>
									</div>
									<fieldset class="sm:col-span-2">
										<legend>{m['commercial.other_contacts']()}</legend>
										{#each contactOptions.filter((option) => option.value !== primaryContactId) as option (option.value)}
											<label class="flex min-h-11 items-center gap-2">
												<Checkbox
													checked={otherContactIds.includes(option.value)}
													onCheckedChange={(checked) => {
														otherContactIds = checked
															? [...otherContactIds, option.value]
															: otherContactIds.filter((id) => id !== option.value);
													}}
												/>
												{option.label}
											</label>
										{/each}
									</fieldset>
								{/if}
							</Collapsible.Content>
						</Collapsible.Root>
						<Button
							type="submit"
							class="justify-self-start"
							disabled={pending || !offerId || (offerId === 'new' && !projectCustomer)}>{m['commercial.link']()}</Button
						>
					{/if}
				</form>
			{:else if projectId}
				<p class="mt-4 text-sm text-muted-foreground">{m['commercial.no_agreement']()}</p>
			{:else}
				<p class="mt-3 text-sm text-muted-foreground">{m['commercial.select_project']()}</p>
			{/if}
		</SettingsSection>
	{:else if access && !loading}
		<p class="text-sm text-muted-foreground">{m['commercial.no_projects']()}</p>
	{/if}
	{#if access?.offers_read}
		<Collapsible.Root class="rounded-lg border border-border">
			<Collapsible.Trigger
				class="flex min-h-11 w-full items-center justify-between gap-3 rounded-lg px-4 py-3 text-left text-sm font-medium hover:bg-muted/50 focus-visible:outline-2 focus-visible:outline-ring [&[data-state=open]>svg]:rotate-180"
			>
				{m['commercial.offers']()}
				<ChevronDown class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
			</Collapsible.Trigger>
			<Collapsible.Content class="space-y-4 border-t px-4 py-4 sm:px-5">
				{#if access.offers_write && clients.some((client) => client.active)}
					<form
						class="grid gap-3 sm:grid-cols-2"
						onsubmit={(e) => {
							e.preventDefault();
							saveOffer();
						}}
					>
						<div class="grid gap-1">
							<label for="offer-customer">{m['commercial.customer']()}</label>
							<SelectField
								id="offer-customer"
								placeholder={m['commercial.choose_customer']()}
								bind:value={clientId}
								options={clients
									.filter((client) => client.active)
									.map((client) => ({ value: client.id, label: client.name }))}
							/>
						</div>
						<div class="grid gap-1">
							<label for="offer-code">{m['commercial.code']()}</label><Input
								id="offer-code"
								bind:value={code}
								required
								maxlength={200}
							/>
						</div>
						<div class="grid gap-1">
							<label for="offer-accepted">{m['commercial.accepted']()}</label><Input
								id="offer-accepted"
								type="date"
								bind:value={acceptedOn}
								required
							/>
						</div>
						<div class="grid gap-1">
							<label for="offer-po">{m['commercial.po']()}</label><Input
								id="offer-po"
								bind:value={purchaseOrder}
								maxlength={200}
							/>
						</div>
						<Button type="submit" class="justify-self-start" disabled={pending || !clientId}
							>{m['commercial.add_offer']()}</Button
						>
					</form>
				{/if}
				{#if offers.length}
					<div class="mt-4 grid gap-2">
						<label for="document-offer">{m['commercial.document_offer']()}</label>
						<SelectField
							id="document-offer"
							placeholder={m['commercial.choose_offer']()}
							bind:value={documentOfferId}
							options={offers.map((offer) => ({ value: offer.id, label: offerLabel(offer) }))}
						/>
						{#if documentOfferId}
							{#key documentOfferId}<OfferDocuments
									{slug}
									offerId={documentOfferId}
									writable={access.offers_write}
								/>{/key}
						{/if}
					</div>
				{:else}
					<p class="text-sm text-muted-foreground">{m['commercial.no_offers']()}</p>
				{/if}
			</Collapsible.Content>
		</Collapsible.Root>
	{/if}
</div>
<PageTitle parts={[m['commercial.title'](), m['settings.title']()]} />
