<script lang="ts">
	import { getLocale, m } from '$lib/features/i18n/messages';
	import { formatBudgetHours } from './work-order-budget-format';

	let { count, amount, available }: { count: number; amount?: number; available?: number } = $props();

	const currency = $derived(new Intl.NumberFormat(getLocale(), { style: 'currency', currency: 'EUR' }));
</script>

<span class="flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground">
	<span>{m['work_orders.result_count']({ count })}</span>
	{#if amount !== undefined}
		<span>{m['work_orders.total_amount']({ amount: currency.format(amount / 100) })}</span>
	{/if}
	{#if available !== undefined}
		<span>{m['work_orders.total_available']({ hours: formatBudgetHours(available) })}</span>
	{/if}
</span>
