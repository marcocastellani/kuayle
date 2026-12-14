<script lang="ts">
	import { getProjectBudget, setProjectBudget, type ProjectBudget } from '$lib/api/work-order-budgets';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { m } from '$lib/features/i18n/messages';
	import { budgetInputMinutes, formatBudgetHours } from './work-order-budget-format';

	let { slug, project, revision = 0 }: { slug: string; project: string; revision?: number } = $props();
	let budget = $state<ProjectBudget>();
	let loading = $state(true);
	let pending = $state(false);
	let error = $state('');
	let hours = $state<number | undefined>();

	function apply(result: ProjectBudget) {
		budget = result;
		hours = result.operating_minutes === null ? undefined : result.operating_minutes / 60;
	}

	$effect(() => {
		const activeSlug = slug;
		const activeProject = project;
		void revision;
		let current = true;
		loading = true;
		error = '';
		void getProjectBudget(activeSlug, activeProject)
			.then((result) => { if (current) apply(result); })
			.catch(() => { if (current) error = m['commercial.load_error'](); })
			.finally(() => { if (current) loading = false; });
		return () => { current = false; };
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (!budget?.can_edit || pending) return;
		const activeSlug = slug;
		const activeProject = project;
		pending = true;
		error = '';
		try {
			const result = await setProjectBudget(activeSlug, activeProject, budgetInputMinutes(hours));
			if (activeSlug === slug && activeProject === project) apply(result);
		} catch {
			if (activeSlug === slug && activeProject === project) error = m['commercial.save_error']();
		} finally {
			pending = false;
		}
	}
</script>

<section class="space-y-3 rounded-lg border p-4" aria-labelledby="operating-budget-title">
	<h2 id="operating-budget-title" class="font-semibold">{m['work_order_budget.project']()}</h2>
	{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
	{#if loading}
		<p role="status" class="text-sm">{m['common.loading']()}</p>
	{:else if budget}
		<dl class="grid gap-3 text-sm sm:grid-cols-3">
			<div><dt>{m['work_order_budget.operating']()}</dt><dd class="font-semibold">{formatBudgetHours(budget.operating_minutes)}</dd></div>
			<div><dt>{m['work_order_budget.coverage']()}</dt><dd class="font-semibold">{formatBudgetHours(budget.commercial_minutes)}</dd></div>
			<div><dt>{m['work_order_budget.uncovered']()}</dt><dd class="font-semibold">{formatBudgetHours(budget.uncovered_minutes)}</dd></div>
		</dl>
		{#if budget.can_edit}
			<form class="flex flex-wrap items-end gap-3" onsubmit={save}>
				<div class="space-y-1">
					<Label for="operating-budget-hours">{m['work_order_budget.operating_hours']()}</Label>
					<Input id="operating-budget-hours" type="number" min="0" step="any" bind:value={hours} />
				</div>
				<Button type="submit" disabled={pending || budgetInputMinutes(hours) === budget.operating_minutes}>
					{m['common.save']()}
				</Button>
			</form>
		{/if}
	{/if}
</section>
