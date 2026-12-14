<script lang="ts">
	import {
		getWorkOrderEconomics,
		updateWorkOrderEconomics,
		type EditableBillingStatus,
		type WorkOrderEconomics
	} from '$lib/api/work-order-economics';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { getLocale, m } from '$lib/features/i18n/messages';
	import { formatBudgetHours } from './work-order-budget-format';
	import { workOrderBillingLabels } from './work-order-list';

	let { slug, orderId }: { slug: string; orderId: string } = $props();

	let economics = $state<WorkOrderEconomics>();
	let cost = $state<number | undefined>();
	let billedHours = $state<number | undefined>();
	let billing = $state<EditableBillingStatus | undefined>();
	let loading = $state(true);
	let saving = $state(false);
	let error = $state('');

	const billingStatuses: EditableBillingStatus[] = ['unbilled', 'partially_billed', 'billed'];
	const statuses = $derived(billingStatuses.map((value) => ({ value, label: workOrderBillingLabels(value) })));
	const currency = $derived(new Intl.NumberFormat(getLocale(), { style: 'currency', currency: 'EUR' }));

	function install(result: WorkOrderEconomics) {
		economics = result;
		cost = result.cost_cents === undefined ? undefined : result.cost_cents / 100;
		billedHours = result.billed_minutes === undefined ? undefined : result.billed_minutes / 60;
		billing = result.billing_status === 'not_billable' ? undefined : result.billing_status;
	}

	$effect(() => {
		let current = true;
		loading = true;
		error = '';
		getWorkOrderEconomics(slug, orderId)
			.then((result) => { if (current) install(result); })
			.catch(() => { if (current) error = m['commercial.load_error'](); })
			.finally(() => { if (current) loading = false; });
		return () => { current = false; };
	});

	async function save(change: Parameters<typeof updateWorkOrderEconomics>[2]) {
		saving = true;
		error = '';
		try {
			install(await updateWorkOrderEconomics(slug, orderId, change));
		} catch (reason) {
			const failure = reason as { status?: number; error?: { code?: string } } | undefined;
			if (failure?.status === 403 || failure?.status === 404) {
				economics = undefined;
				error = m['commercial.denied']();
			} else {
				error = failure?.error?.code === 'WORK_ORDER_BILLING_AMOUNT'
					? m['work_order_economics.billing_amount']()
					: m['commercial.save_error']();
			}
		} finally {
			saving = false;
		}
	}

	function saveCost(event: SubmitEvent) {
		event.preventDefault();
		void save({ cost_cents: cost === undefined ? null : Math.round(cost * 100) });
	}

	function saveBilling(event: SubmitEvent) {
		event.preventDefault();
		if (!billing) return;
		void save({
			billing_status: billing,
			billed_minutes: billing === 'partially_billed' && billedHours !== undefined ? Math.round(billedHours * 60) : undefined
		});
	}
</script>

<div class="space-y-5">
	{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
	{#if loading}
		<p role="status" class="text-sm text-muted-foreground">{m['common.loading']()}</p>
	{:else if economics}
		<dl class="grid gap-4 text-sm sm:grid-cols-2 lg:grid-cols-3">
			<div>
				<dt class="text-muted-foreground">{m['work_order_budget.current']()}</dt>
				<dd>{formatBudgetHours(economics.budget_minutes)}</dd>
			</div>
			{#if economics.revenue_cents !== undefined}
				<div>
					<dt class="text-muted-foreground">{m['work_order_economics.revenue']()}</dt>
					<dd>{currency.format(economics.revenue_cents / 100)}</dd>
				</div>
			{/if}
			{#if economics.can_read_costs}
				<div>
					<dt class="text-muted-foreground">{m['work_order_economics.cost']()}</dt>
					<dd>{economics.cost_cents === undefined ? '—' : currency.format(economics.cost_cents / 100)}</dd>
				</div>
			{/if}
			{#if economics.margin_cents !== undefined}
				<div>
					<dt class="text-muted-foreground">{m['work_order_economics.margin']()}</dt>
					<dd>{currency.format(economics.margin_cents / 100)}</dd>
				</div>
			{/if}
			{#if economics.billing_status}
				<div>
					<dt class="text-muted-foreground">{m['work_orders.billing']()}</dt>
					<dd>{workOrderBillingLabels(economics.billing_status)}</dd>
				</div>
			{/if}
			{#if economics.billed_minutes !== undefined}
				<div>
					<dt class="text-muted-foreground">{m['work_order_economics.billed_hours']()}</dt>
					<dd>{formatBudgetHours(economics.billed_minutes)}</dd>
				</div>
			{/if}
		</dl>

		{#if economics.can_edit_cost}
			<form class="flex flex-wrap items-end gap-3 border-t pt-4 mobile-touch-targets" onsubmit={saveCost}>
				<div class="space-y-1">
					<Label for="work-order-cost">{m['work_order_economics.edit_cost']()}</Label>
					<Input id="work-order-cost" type="number" step="0.01" min="0" max="1000000000" bind:value={cost} disabled={saving} />
				</div>
				<Button type="submit" variant="outline" disabled={saving}>{m['work_order_economics.save_cost']()}</Button>
			</form>
		{/if}
		{#if economics.can_confirm_billing}
			<form class="flex flex-wrap items-end gap-3 border-t pt-4 mobile-touch-targets" onsubmit={saveBilling}>
				<div class="space-y-1">
					<Label for="work-order-billing">{m['work_orders.billing']()}</Label>
					<SelectField id="work-order-billing" bind:value={billing} options={statuses} disabled={saving} />
				</div>
				{#if billing === 'partially_billed'}
					<div class="space-y-1">
						<Label for="work-order-billed-hours">{m['work_order_economics.billed_hours']()}</Label>
						<Input id="work-order-billed-hours" type="number" step="any" min="0" max="1000000000" bind:value={billedHours} disabled={saving} />
					</div>
				{/if}
				<Button type="submit" variant="outline" disabled={saving || !billing}>{m['work_order_economics.save_billing']()}</Button>
			</form>
		{/if}
	{/if}
</div>
