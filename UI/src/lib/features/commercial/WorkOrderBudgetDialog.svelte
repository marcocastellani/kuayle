<script lang="ts">
	import { getWorkOrderBudget, reviseWorkOrderBudget, type WorkOrderBudget } from '$lib/api/work-order-budgets';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { Textarea } from '$lib/components/ui/textarea';
	import { getLocale, m } from '$lib/features/i18n/messages';
	import { budgetInputMinutes, formatBudgetHours } from './work-order-budget-format';

	let { slug, order, code, onUpdate }: {
		slug: string;
		order: string;
		code: string;
		onUpdate: (minutes: number | null) => void;
	} = $props();

	let open = $state(false);
	let budget = $state<WorkOrderBudget>();
	let loading = $state(false);
	let pending = $state(false);
	let error = $state('');
	let hours = $state<number | undefined>();
	let reason = $state('');
	const hoursId = $derived(`work-order-budget-hours-${order}`);
	const reasonId = $derived(`work-order-budget-reason-${order}`);

	async function load() {
		loading = true;
		error = '';
		budget = undefined;
		reason = '';
		try {
			const result = await getWorkOrderBudget(slug, order);
			budget = result;
			hours = result.budget_minutes === null ? undefined : result.budget_minutes / 60;
		} catch {
			error = m['commercial.load_error']();
		} finally {
			loading = false;
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (!budget?.can_edit || !reason.trim() || pending) return;
		pending = true;
		error = '';
		try {
			budget = await reviseWorkOrderBudget(slug, order, budgetInputMinutes(hours), reason.trim());
			reason = '';
			onUpdate(budget.budget_minutes);
		} catch {
			error = m['commercial.save_error']();
		} finally {
			pending = false;
		}
	}

	function onOpenChange(next: boolean) {
		open = next;
		if (next && !pending && !loading) void load();
	}
</script>

<Dialog.Root {open} {onOpenChange}>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="outline" aria-label={m['work_order_budget.open']({ code })}>
				{m['work_order_budget.title']()}
			</Button>
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Content class="settings-dialog max-h-[85dvh] overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title>{m['work_order_budget.open']({ code })}</Dialog.Title>
		</Dialog.Header>
		{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
		{#if loading}
			<p role="status">{m['common.loading']()}</p>
		{:else if budget}
			<dl class="grid grid-cols-2 gap-3 text-sm">
				<div><dt>{m['work_order_budget.original']()}</dt><dd class="font-semibold">{formatBudgetHours(budget.original_minutes)}</dd></div>
				<div><dt>{m['work_order_budget.current']()}</dt><dd class="font-semibold">{formatBudgetHours(budget.budget_minutes)}</dd></div>
			</dl>
			{#if budget.can_edit}
				<form class="space-y-3" onsubmit={save}>
					<div class="space-y-1">
						<Label for={hoursId}>{m['work_order_budget.hours']()}</Label>
						<Input id={hoursId} type="number" step="any" min="0" bind:value={hours} />
					</div>
					<div class="space-y-1">
						<Label for={reasonId}>{m['work_order_budget.reason']()}</Label>
						<Textarea id={reasonId} bind:value={reason} maxlength={4000} required />
					</div>
					<Button type="submit" disabled={pending || !reason.trim() || budgetInputMinutes(hours) === budget.budget_minutes}>
						{m['work_order_budget.revise']()}
					</Button>
				</form>
			{/if}
			{#if budget.revisions.length}
				<section aria-label={m['work_order_budget.history']()}>
					<h3 class="font-medium">{m['work_order_budget.history']()}</h3>
					<ol class="divide-y text-sm">
						{#each budget.revisions as revision}
							<li class="py-2">
								<p>{formatBudgetHours(revision.previous_minutes)} → {formatBudgetHours(revision.budget_minutes)}</p>
								<p class="text-muted-foreground">
									{revision.actor_name || revision.actor_id}
									·
									<time datetime={revision.recorded_at}>{new Date(revision.recorded_at).toLocaleString(getLocale())}</time>
								</p>
								<p class="whitespace-pre-wrap break-words">{revision.reason}</p>
							</li>
						{/each}
					</ol>
				</section>
			{/if}
		{/if}
	</Dialog.Content>
</Dialog.Root>
