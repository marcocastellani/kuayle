<script lang="ts">
	import { estimateCard, getCardProgress, type CardProgress } from '$lib/api/work-order-progress';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import BudgetMeter from '$lib/features/commercial/BudgetMeter.svelte';
	import { budgetInputMinutes } from '$lib/features/commercial/work-order-budget-format';
	import { m } from '$lib/features/i18n/messages';

	let { slug, issueId, revision }: { slug: string; issueId: string; revision: number } = $props();
	let progress = $state<CardProgress>();
	let hours = $state<number | undefined>();
	let pending = $state(false);
	let error = $state('');
	const id = $props.id();

	function show(result: CardProgress) {
		progress = result;
		hours = result.estimate_minutes == null ? undefined : result.estimate_minutes / 60;
	}

	$effect(() => {
		const workspace = slug;
		const card = issueId;
		void revision;
		let current = true;
		void getCardProgress(workspace, card).then((result) => {
			if (current && typeof result?.consumed_minutes === 'number') show(result);
		}).catch((reason) => {
			if (!current) return;
			progress = undefined;
			if (![403, 404].includes(reason?.status)) error = m['commercial.load_error']();
		});
		return () => { current = false; };
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (pending || !progress?.can_plan) return;
		pending = true;
		error = '';
		try {
			show(await estimateCard(slug, issueId, budgetInputMinutes(hours)));
		} catch {
			error = m['commercial.save_error']();
		} finally {
			pending = false;
		}
	}
</script>

{#if progress || error}
	<section class="space-y-3 rounded-lg border p-3" aria-label={m['work_progress.title']()}>
		{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
		{#if progress}
			<BudgetMeter label={m['work_progress.card']()} consumed={progress.consumed_minutes} budget={progress.estimate_minutes} status={progress.budget_status} />
			{#if progress.order_consumed_minutes != null}
				<BudgetMeter label={m['work_progress.order']()} consumed={progress.order_consumed_minutes} budget={progress.order_budget_minutes} status={progress.order_budget_status} />
			{/if}
			{#if progress.can_plan}
				<form class="mobile-touch-targets flex flex-wrap items-end gap-2" onsubmit={save}>
					<div class="space-y-1">
						<Label for={id}>{m['work_progress.estimate']()}</Label>
						<Input {id} type="number" step="any" min="0" bind:value={hours} />
					</div>
					<Button type="submit" size="sm" disabled={pending || budgetInputMinutes(hours) === progress.estimate_minutes}>
						{m['common.save']()}
					</Button>
				</form>
			{/if}
		{/if}
	</section>
{/if}
