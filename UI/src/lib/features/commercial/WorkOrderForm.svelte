<script lang="ts">
	import { onMount } from 'svelte';
	import { listClients, type Client } from '$lib/api/clients';
	import { listOffers, type Offer } from '$lib/api/commercial';
	import {
		createWorkOrder,
		getWorkOrder,
		updateWorkOrder,
		type WorkOrder,
		type WorkOrderModel
	} from '$lib/api/work-orders';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { Textarea } from '$lib/components/ui/textarea';
	import { m } from '$lib/features/i18n/messages';

	let {
		slug,
		projectId,
		orderId,
		onSaved,
		onClose,
		onLostAccess
	}: {
		slug: string;
		projectId: string;
		orderId?: string;
		onSaved: (order: WorkOrder) => void;
		onClose: () => void;
		onLostAccess: () => void;
	} = $props();

	let clients = $state<Client[]>([]);
	let offers = $state<Offer[]>([]);
	let clientId = $state('');
	let offerId = $state('none');
	let code = $state('');
	let description = $state('');
	let startsOn = $state('');
	let dueOn = $state('');
	let model = $state<WorkOrderModel>('fixed');
	let amount = $state('');
	let budgetMinutes = $state<number | undefined>();
	let loading = $state(true);
	let ready = $state(false);
	let saving = $state(false);
	let error = $state('');
	let mounted = false;

	const clientOptions = $derived(
		clients
			.filter((client) => client.active || client.id === clientId)
			.map((client) => ({ value: client.id, label: client.name }))
	);
	const offerOptions = $derived([
		{ value: 'none', label: m['commercial.none']() },
		...offers.filter((offer) => offer.client_id === clientId).map((offer) => ({ value: offer.id, label: offer.code }))
	]);
	const amountLabel = $derived(model === 'fixed' ? m['commercial.agreed_price']() : m['commercial.hourly_rate']());

	onMount(() => {
		mounted = true;
		void load();
		return () => {
			mounted = false;
		};
	});

	async function load() {
		try {
			const [availableClients, availableOffers, order] = await Promise.all([
				listClients(slug),
				listOffers(slug, projectId),
				orderId ? getWorkOrder(slug, orderId) : undefined
			]);
			if (!mounted) return;
			clients = availableClients;
			offers = availableOffers;
			if (order) {
				if (!order.can_edit || order.amount_cents === undefined) {
					onLostAccess();
					return;
				}
				clientId = order.client_id;
				offerId = order.offer_id ?? 'none';
				code = order.code;
				description = order.description;
				startsOn = order.starts_on ?? '';
				dueOn = order.due_on ?? '';
				model = order.model;
				amount = (order.amount_cents / 100).toFixed(2);
			}
			ready = true;
		} catch (reason) {
			if (!mounted) return;
			if ([403, 404].includes((reason as { status?: number })?.status ?? 0)) onLostAccess();
			else error = m['commercial.load_error']();
		} finally {
			if (mounted) loading = false;
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (saving || !ready || !clientId || !description.trim()) return;
		const cents = Math.round(Number(amount.replace(',', '.')) * 100);
		if (!/^\d+(?:[.,]\d{1,2})?$/.test(amount) || !Number.isSafeInteger(cents) || cents <= 0) {
			error = m['work_orders.invalid_amount']();
			return;
		}
		if (startsOn && dueOn && dueOn < startsOn) {
			error = m['work_orders.invalid_dates']();
			return;
		}

		saving = true;
		error = '';
		try {
			const fields = {
				client_id: clientId,
				offer_id: offerId === 'none' ? null : offerId,
				code: code.trim(),
				description: description.trim(),
				starts_on: startsOn || null,
				due_on: dueOn || null,
				model,
				amount_cents: cents
			};
			const updated = orderId
				? await updateWorkOrder(slug, orderId, fields)
				: await createWorkOrder(slug, projectId, { ...fields, budget_minutes: budgetMinutes ?? null });
			if (mounted) onSaved(updated);
		} catch (reason) {
			if (!mounted) return;
			const response = reason as { status?: number; error?: { code?: string } } | undefined;
			if ([403, 404].includes(response?.status ?? 0)) onLostAccess();
			else {
				error =
					response?.error?.code === 'WORK_ORDER_CODE_CONFLICT'
						? m['work_orders.code_conflict']()
						: m['commercial.save_error']();
			}
		} finally {
			if (mounted) saving = false;
		}
	}
</script>

<Dialog.Root open={true} onOpenChange={(open) => {
	if (!open && !saving) onClose();
}}>
	<Dialog.Content class="max-h-[80dvh] overflow-y-auto sm:max-w-lg" showCloseButton={false}>
		<Dialog.Header>
			<Dialog.Title>{orderId ? m['work_orders.edit_title']() : m['work_orders.create']()}</Dialog.Title>
		</Dialog.Header>

		{#if loading}
			<p role="status" class="text-muted-foreground">{m['common.loading']()}</p>
		{/if}
		{#if error}
			<p role="alert" class="text-destructive">{error}</p>
		{/if}

		<form class="mobile-touch-targets grid gap-4" onsubmit={save}>
			{#if ready}
				<div class="grid gap-3 sm:grid-cols-2">
					<div class="grid gap-1.5">
						<Label for="work-order-customer">{m['commercial.customer']()}</Label>
						<SelectField
							id="work-order-customer"
							bind:value={() => clientId, (value) => {
								clientId = value ?? '';
								offerId = 'none';
							}}
							options={clientOptions}
							placeholder={m['commercial.choose_customer']()}
							disabled={saving}
						/>
					</div>
					<div class="grid gap-1.5">
						<Label for="work-order-offer">{m['commercial.accepted_offer']()}</Label>
						<SelectField id="work-order-offer" bind:value={offerId} options={offerOptions} disabled={saving || !clientId} />
					</div>
				</div>
				<div class="grid gap-1.5">
					<Label for="work-order-code">{m['work_orders.code']()}</Label>
					<Input
						id="work-order-code"
						bind:value={code}
						placeholder={orderId ? undefined : m['work_orders.code_auto']()}
						maxlength={100}
						required={!!orderId}
						disabled={saving}
					/>
				</div>
				<div class="grid gap-1.5">
					<Label for="work-order-description">{m['commercial.description']()}</Label>
					<Textarea id="work-order-description" bind:value={description} maxlength={4000} required disabled={saving} />
				</div>
				<div class="grid gap-3 sm:grid-cols-2">
					<div class="grid gap-1.5">
						<Label for="work-order-start">{m['work_orders.start_date']()}</Label>
						<Input id="work-order-start" type="date" bind:value={startsOn} disabled={saving} />
					</div>
					<div class="grid gap-1.5">
						<Label for="work-order-due">{m['issue.due_date']()}</Label>
						<Input id="work-order-due" type="date" bind:value={dueOn} disabled={saving} />
					</div>
					<div class="grid gap-1.5">
						<Label for="work-order-model">{m['commercial.model']()}</Label>
						<SelectField
							id="work-order-model"
							bind:value={model}
							options={[
								{ value: 'fixed', label: m['commercial.fixed']() },
								{ value: 'hourly', label: m['commercial.hourly']() }
							]}
							disabled={saving}
						/>
					</div>
					<div class="grid gap-1.5">
						<Label for="work-order-amount">{amountLabel}</Label>
						<Input id="work-order-amount" inputmode="decimal" bind:value={amount} required disabled={saving} />
					</div>
				</div>
				{#if !orderId}
					<div class="grid gap-1.5">
						<Label for="work-order-budget">{m['commercial.original_budget']()}</Label>
						<Input id="work-order-budget" type="number" min={0} step={1} bind:value={budgetMinutes} disabled={saving} />
					</div>
				{/if}
			{/if}
			<Dialog.Footer>
				<Button type="button" variant="outline" onclick={onClose} disabled={saving}>{m['common.cancel']()}</Button>
				{#if ready}
					<Button type="submit" disabled={saving || !clientId}>{m['common.save']()}</Button>
				{/if}
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
