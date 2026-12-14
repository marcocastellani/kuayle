<script lang="ts">
	import {
		activeWorkOrderOptions,
		assignCardWorkOrder,
		cardWorkOrderTransfers,
		getCardWorkOrder,
		type CardWorkOrder,
		type WorkOrderTransferRecord
	} from '$lib/api/card-work-order';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import { getLocale, m } from '$lib/features/i18n/messages';
	import { workOrderStatusLabel } from '$lib/features/commercial/work-order-status';
	import WorkOrderTransferDialog from '$lib/features/commercial/WorkOrderTransferDialog.svelte';
	import { formatBudgetHours } from '$lib/features/commercial/work-order-budget-format';

	let { slug, issueId, projectId, onChanged }: { slug: string; issueId: string; projectId: string | null; onChanged: () => void } = $props();
	let association = $state<CardWorkOrder>();
	let options = $state<{value: string; label: string}[]>([]);
	let destination = $state('');
	let pending = $state(false);
	let error = $state('');
	let transfers = $state<WorkOrderTransferRecord[]>([]);
	let transferOpen = $state(false);
	let revision = $state(0);

	$effect(() => {
		const workspace = slug;
		const card = issueId;
		const project = projectId;
		void revision;
		let current = true;
		association = undefined;
		options = [];
		transfers = [];
		destination = '';
		error = '';
		void getCardWorkOrder(workspace, card).then(async (result) => {
			if (!current) return;
			association = result;
			if (result.work_order) {
				void cardWorkOrderTransfers(workspace, card)
					.then((records) => { if (current) transfers = records; })
					.catch(() => {});
			}
			if (project && result.can_assign) {
				const choices = await activeWorkOrderOptions(workspace, project);
				if (current) options = choices;
			}
		}).catch((reason) => {
			if (current && ![403, 404].includes(reason?.status)) error = m['commercial.load_error']();
		});
		return () => { current = false; };
	});

	async function assign(event: SubmitEvent) {
		event.preventDefault();
		if (!projectId || !destination || pending) return;
		pending = true;
		error = '';
		try {
			association = await assignCardWorkOrder(slug, issueId, destination);
			onChanged();
		} catch {
			error = m['commercial.save_error']();
		} finally {
			pending = false;
		}
	}
</script>

{#if association || error}
	<section class="space-y-2 text-sm" aria-label={m['card_work_order.label']()}>
		<h3 class="font-medium">{m['card_work_order.label']()}</h3>
		{#if error}<p role="alert" class="text-destructive">{error}</p>{/if}
		{#if association?.work_order}
			<div class="flex flex-wrap items-center gap-2">
				<a class="underline underline-offset-2" href="/{slug}/projects/work-orders/{association.work_order.id}">{association.work_order.code}</a>
				<Badge variant="outline">{workOrderStatusLabel(association.work_order.status)}</Badge>
				{#if association.can_transfer && projectId}
					<Button size="sm" variant="outline" onclick={() => (transferOpen = true)}>{m['work_order_transfer.open']()}</Button>
				{/if}
			</div>
			{#if association.can_transfer && projectId}
				<WorkOrderTransferDialog bind:open={transferOpen} {slug} {projectId} cardIds={[issueId]}
					currentWorkOrderId={association.work_order.id}
					onTransferred={() => { revision += 1; onChanged(); }} />
			{/if}
		{:else if association}
			<p class="text-muted-foreground">{m['card_work_order.none']()}</p>
			{#if association.can_assign && options.length}
				<form class="flex flex-wrap items-center gap-2" onsubmit={assign}>
					<SelectField aria-label={m['card_work_order.label']()} {options} bind:value={destination} placeholder={m['card_work_order.choose']()} disabled={pending} />
					<Button type="submit" size="sm" disabled={!destination || pending}>{m['card_work_order.assign']()}</Button>
				</form>
			{/if}
		{/if}
		{#if transfers.length}
			<ol class="divide-y text-xs" aria-label={m['work_order_transfer.history']()}>
				{#each transfers as transfer (transfer.id)}
					<li class="py-1.5">
						<p>{transfer.source_code ?? m['card_work_order.none']()} → {transfer.destination_code}</p>
						<p class="text-muted-foreground">
							{transfer.mode === 'unbilled' ? m['work_order_transfer.mode_unbilled']() : m['work_order_transfer.mode_remaining']()}
							· {m['work_order_transfer.history_hours']({ moved: formatBudgetHours(transfer.transferred_minutes), kept: formatBudgetHours(transfer.retained_minutes) })}
						</p>
						<p class="text-muted-foreground">
							{transfer.actor_name || transfer.actor_id}
							· <time datetime={transfer.changed_at}>{new Date(transfer.changed_at).toLocaleString(getLocale())}</time>
						</p>
						{#if transfer.reason}<p class="whitespace-pre-wrap break-words">{transfer.reason}</p>{/if}
					</li>
				{/each}
			</ol>
		{/if}
	</section>
{/if}
