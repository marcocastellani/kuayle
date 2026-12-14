<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import { Progress } from '$lib/components/ui/progress';
	import { getLocale, m } from '$lib/features/i18n/messages';
	import type { WorkOrderBudgetStatus } from '$lib/api/work-orders';
	import { formatBudgetHours } from './work-order-budget-format';

	let { consumed, budget, status }: { consumed: number; budget: number | null; status?: WorkOrderBudgetStatus } = $props();

	const ratio = $derived(budget && budget > 0 ? consumed / budget : undefined);
	const percentFormat = new Intl.NumberFormat(getLocale(), { style: 'percent', maximumFractionDigits: 1 });
	const colors = {
		regular: '[&_[data-slot=progress-indicator]]:bg-[var(--color-success)]',
		attention: '[&_[data-slot=progress-indicator]]:bg-[var(--color-warning)]',
		over_budget: '[&_[data-slot=progress-indicator]]:bg-[var(--color-error)]'
	};
	const labels = {
		regular: m['work_orders.budget_regular'],
		attention: m['work_orders.budget_attention'],
		over_budget: m['work_orders.budget_over']
	};
</script>

<div class="max-w-72 space-y-1">
	<div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
		<span>
			{budget === null
				? m['work_orders.hours_consumed']({ hours: formatBudgetHours(consumed) })
				: m['work_orders.hours_against_budget']({ hours: formatBudgetHours(consumed), budget: formatBudgetHours(budget) })}
		</span>
		{#if ratio !== undefined}<span class="tabular-nums">{percentFormat.format(ratio)}</span>{/if}
		{#if status}<Badge variant="outline">{labels[status]()}</Badge>{/if}
	</div>
	{#if ratio !== undefined}
		<Progress
			value={Math.min(100, ratio * 100)}
			class={status ? colors[status] : undefined}
			aria-label={m['work_orders.progress']()}
			aria-valuetext={percentFormat.format(ratio)}
		/>
	{/if}
</div>

