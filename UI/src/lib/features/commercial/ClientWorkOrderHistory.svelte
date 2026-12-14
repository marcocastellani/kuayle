<script lang="ts">
	import { listWorkOrders, type WorkOrder } from '$lib/api/work-orders';
	import { Badge } from '$lib/components/ui/badge';
	import * as Table from '$lib/components/ui/table';
	import { getLocale, m } from '$lib/features/i18n/messages';
	import { formatBudgetHours } from './work-order-budget-format';
	import { clientWorkOrderSummary, workOrderBillingLabels } from './work-order-list';
	import { workOrderStatusLabel } from './work-order-status';

	/**
	 * A customer's work orders across every project the reader can open. The
	 * API returns only authorized rows and amounts, so the totals cover nothing else.
	 */
	let { slug, clientId }: { slug: string; clientId: string } = $props();

	let orders = $state<WorkOrder[]>([]);
	let loaded = $state(false);
	let error = $state('');
	const summary = $derived(clientWorkOrderSummary(orders));
	const currency = $derived(new Intl.NumberFormat(getLocale(), { style: 'currency', currency: 'EUR' }));
	const headingId = $derived(`client-work-orders-${clientId}`);

	$effect(() => {
		const workspace = slug;
		const client = clientId;
		let live = true;
		loaded = false;
		error = '';
		orders = [];
		void listWorkOrders(workspace, '', { client_id: client })
			.then((rows) => { if (live) orders = rows; })
			.catch((reason) => { if (live && ![403, 404].includes(reason?.status)) error = m['client_work_orders.load_error'](); })
			.finally(() => { if (live) loaded = true; });
		return () => { live = false; };
	});
</script>

{#if loaded}
	<section class="mt-4 space-y-3 border-t pt-4 text-sm" aria-labelledby={headingId}>
		<h3 id={headingId} class="font-semibold">{m['client_work_orders.title']()}</h3>
		{#if error}
			<p role="alert" class="text-destructive">{error}</p>
		{:else if !orders.length}
			<p class="text-muted-foreground">{m['work_orders.empty']()}</p>
		{:else}
			<p>{m['work_orders.result_count']({ count: summary.count })}</p>
			<dl class="grid grid-cols-2 gap-3 sm:grid-cols-3">
				{#if summary.value !== undefined}
					<div><dt class="text-muted-foreground">{m['client_work_orders.value']()}</dt><dd class="font-semibold">{currency.format(summary.value / 100)}</dd></div>
				{/if}
				<div><dt class="text-muted-foreground">{m['client_work_orders.consumed']()}</dt><dd class="font-semibold">{formatBudgetHours(summary.consumed)}</dd></div>
				{#if summary.available !== undefined}
					<div><dt class="text-muted-foreground">{m['client_work_orders.remaining']()}</dt><dd class="font-semibold">{formatBudgetHours(summary.available)}</dd></div>
				{/if}
			</dl>
			{#if summary.value !== undefined}
				<p class="text-xs text-muted-foreground">
					{m['client_work_orders.value_hint']()}
					{#if summary.unvalued}{m['client_work_orders.value_partial']({ n: summary.unvalued })}{/if}
				</p>
			{/if}
			{#if summary.billing.length}
				<ul class="flex flex-wrap gap-2" aria-label={m['work_orders.billing']()}>
					{#each summary.billing as [status, count] (status)}
						<li><Badge variant="outline">{m['client_work_orders.billing_count']({ status: workOrderBillingLabels(status), count })}</Badge></li>
					{/each}
				</ul>
			{/if}
			<Table.Root aria-labelledby={headingId}>
				<Table.Header>
					<Table.Row>
						<Table.Head>{m['work_orders.code']()}</Table.Head>
						<Table.Head>{m['client_work_orders.project']()}</Table.Head>
						<Table.Head>{m['work_orders.status']()}</Table.Head>
						{#if summary.value !== undefined}<Table.Head class="text-right">{m['client_work_orders.order_value']()}</Table.Head>{/if}
						<Table.Head class="text-right">{m['client_work_orders.hours']()}</Table.Head>
						<Table.Head class="text-right">{m['work_orders.available']()}</Table.Head>
						<Table.Head>{m['work_orders.billing']()}</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each orders as order (order.id)}
						<Table.Row>
							<Table.Cell><a class="underline underline-offset-2" href="/{slug}/projects/work-orders/{order.id}">{order.code}</a></Table.Cell>
							<Table.Cell>{order.project_name ?? ''}</Table.Cell>
							<Table.Cell>{workOrderStatusLabel(order.status)}</Table.Cell>
							{#if summary.value !== undefined}
								<Table.Cell class="text-right">{order.value_cents != null ? currency.format(order.value_cents / 100) : '—'}</Table.Cell>
							{/if}
							<Table.Cell class="text-right">
								{formatBudgetHours(order.consumed_minutes ?? 0)}{#if order.budget_minutes != null} / {formatBudgetHours(order.budget_minutes)}{/if}
							</Table.Cell>
							<Table.Cell class="text-right">{order.available_minutes != null ? formatBudgetHours(order.available_minutes) : '—'}</Table.Cell>
							<Table.Cell>{order.billing_status ? workOrderBillingLabels(order.billing_status) : '—'}</Table.Cell>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>
		{/if}
	</section>
{/if}
