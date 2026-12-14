<script lang="ts">
	import type { BudgetConsumptionStatus } from '$lib/api/work-order-progress';
	import { Progress } from '$lib/components/ui/progress';
	import { getLocale, m } from '$lib/features/i18n/messages';
	import { formatBudgetHours } from './work-order-budget-format';

	let { label, consumed, budget, status }: {
		label: string;
		consumed: number;
		budget?: number | null;
		status?: BudgetConsumptionStatus;
	} = $props();

	const percentage = $derived(budget && budget > 0 ? 100 * consumed / budget : undefined);
	const icons = {
		regular: '[&_[data-slot=progress-indicator]]:bg-emerald-500',
		attention: '[&_[data-slot=progress-indicator]]:bg-amber-500',
		over_budget: '[&_[data-slot=progress-indicator]]:bg-destructive'
	};
	const statusLabel = $derived(status ? m[`work_progress.${status}`]() : undefined);
</script>

<div class="space-y-1.5">
	<div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1 text-sm">
		<span class="font-medium">{label}</span>
		<span class="tabular-nums text-muted-foreground">
			{formatBudgetHours(consumed)}{budget == null ? '' : ' / ' + formatBudgetHours(budget)}
			{#if percentage != null}
				· {new Intl.NumberFormat(getLocale(), { style: 'percent', maximumFractionDigits: 1 }).format(percentage / 100)}
			{/if}
		</span>
	</div>
	{#if budget != null}
		<Progress
			value={Math.min(100, percentage ?? (consumed > 0 ? 100 : 0))}
			aria-label={label}
			aria-valuetext={statusLabel}
			class={`h-2 ${status ? icons[status] : ''}`}
		/>
		{#if statusLabel}<p class="text-xs font-medium">{statusLabel}</p>{/if}
	{/if}
</div>
