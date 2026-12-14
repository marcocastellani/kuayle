<script lang="ts">
	import { getWorkOrderActuals, type WorkOrderActuals } from '$lib/api/work-order-activity';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import * as Table from '$lib/components/ui/table';
	import { m } from '$lib/features/i18n/messages';
	import { formatBudgetHours } from './work-order-budget-format';

	let { slug, orderId }: { slug: string; orderId: string } = $props();

	let report = $state<WorkOrderActuals>();
	let from = $state('');
	let to = $state('');
	let period = $state({ from: '', to: '' });
	let loading = $state(true);
	let failed = $state(false);

	$effect(() => {
		let current = true;
		loading = true;
		failed = false;
		getWorkOrderActuals(slug, orderId, period.from, period.to)
			.then((result) => { if (current) report = result; })
			.catch(() => { if (current) failed = true; })
			.finally(() => { if (current) loading = false; });
		return () => { current = false; };
	});

	function filter(event: SubmitEvent) {
		event.preventDefault();
		period = { from, to };
	}
</script>

<div class="space-y-3">
	<form class="flex flex-wrap items-end gap-3 mobile-touch-targets" onsubmit={filter}>
		<div class="space-y-1">
			<Label for="actuals-from">{m['registry.overview.from']()}</Label>
			<Input id="actuals-from" type="date" bind:value={from} max={to || undefined} />
		</div>
		<div class="space-y-1">
			<Label for="actuals-to">{m['registry.overview.to']()}</Label>
			<Input id="actuals-to" type="date" bind:value={to} min={from || undefined} />
		</div>
		<Button type="submit" variant="outline" disabled={loading}>{m['work_order_activity.apply_period']()}</Button>
	</form>

	{#if loading}
		<p role="status" class="text-sm text-muted-foreground">{m['common.loading']()}</p>
	{:else if failed}
		<p role="alert" class="text-sm text-destructive">{m['commercial.load_error']()}</p>
	{:else if report}
		<p class="text-sm">
			{m['work_order_activity.total']()}
			<strong>{formatBudgetHours(report.total_minutes)}</strong>
		</p>
		{#if report.people.length}
			<Table.Root>
				<Table.Header>
					<Table.Row>
						<Table.Head>{m['work_order_activity.person']()}</Table.Head>
						<Table.Head class="text-right">{m['card_time.hours']()}</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each report.people as person (person.author_id)}
						<Table.Row>
							<Table.Cell class="whitespace-normal break-words">{person.author_name || m['common.unknown']()}</Table.Cell>
							<Table.Cell class="text-right tabular-nums">{formatBudgetHours(person.minutes)}</Table.Cell>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>
		{:else}
			<p class="text-sm text-muted-foreground">{m['work_order_activity.no_actuals']()}</p>
		{/if}
	{/if}
</div>
