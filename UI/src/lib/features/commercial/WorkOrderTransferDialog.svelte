<script lang="ts">
	import {
		activeWorkOrderOptions,
		transferCardsToWorkOrder,
		type WorkOrderTransferMode,
		type WorkOrderTransferPlan
	} from '$lib/api/card-work-order';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import * as Alert from '$lib/components/ui/alert';
	import { Button } from '$lib/components/ui/button';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import * as Dialog from '$lib/components/ui/dialog';
	import { Label } from '$lib/components/ui/label';
	import * as RadioGroup from '$lib/components/ui/radio-group';
	import * as Table from '$lib/components/ui/table';
	import { Textarea } from '$lib/components/ui/textarea';
	import { m } from '$lib/features/i18n/messages';
	import { formatBudgetHours } from './work-order-budget-format';

	/**
	 * Assigns or moves cards of one project to an active work order of the same
	 * project. The caller always chooses what happens to booked hours, sees the
	 * preview and confirms a forecast overrun; cancelling changes nothing.
	 */
	let {
		open = $bindable(false),
		slug,
		projectId,
		cardIds,
		currentWorkOrderId = null,
		onTransferred
	}: {
		open?: boolean;
		slug: string;
		projectId: string;
		cardIds: string[];
		currentWorkOrderId?: string | null;
		onTransferred: (plan: WorkOrderTransferPlan) => void;
	} = $props();

	let options = $state<{ value: string; label: string }[]>([]);
	let destination = $state('');
	let mode = $state<WorkOrderTransferMode | ''>('');
	let reason = $state('');
	let confirmed = $state(false);
	let plan = $state<WorkOrderTransferPlan>();
	let loading = $state(false);
	let pending = $state(false);
	let error = $state('');
	const ids = $derived(`work-order-transfer-${cardIds[0] ?? 'none'}`);
	const needsConfirmation = $derived(!!plan && plan.commitment_minutes > 0 && plan.overrun_minutes > 0);

	function reset() {
		destination = '';
		mode = '';
		reason = '';
		confirmed = false;
		plan = undefined;
		error = '';
	}

	$effect(() => {
		if (!open) return;
		const workspace = slug;
		const project = projectId;
		const current = currentWorkOrderId;
		let live = true;
		reset();
		loading = true;
		void activeWorkOrderOptions(workspace, project)
			.then((choices) => { if (live) options = choices.filter((choice) => choice.value !== current); })
			.catch(() => { if (live) error = m['commercial.load_error'](); })
			.finally(() => { if (live) loading = false; });
		return () => { live = false; };
	});

	// Preview whenever the destination or the mode changes.
	$effect(() => {
		const target = destination;
		const chosen = mode;
		const cards = [...cardIds];
		if (!open || !target || !chosen) return;
		let live = true;
		plan = undefined;
		confirmed = false;
		error = '';
		void transferCardsToWorkOrder(slug, projectId, {
			card_ids: cards, destination_id: target, mode: chosen, preview: true, confirm_overrun: false, reason: ''
		}).then((result) => { if (live) plan = result; })
			.catch((reason) => { if (live) error = transferError(reason); });
		return () => { live = false; };
	});

	function transferError(reason: { status?: number; error?: { code?: string } }) {
		switch (reason?.error?.code) {
			case 'WORK_ORDER_INACTIVE': return m['work_order_transfer.inactive']();
			case 'WORK_ORDER_ALREADY_ASSIGNED': return m['work_order_transfer.already_assigned']();
		}
		if (reason?.status === 403 || reason?.status === 404) return m['work_order_transfer.denied']();
		return m['commercial.save_error']();
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (!destination || !mode || !plan || pending || (needsConfirmation && !confirmed)) return;
		pending = true;
		error = '';
		try {
			const result = await transferCardsToWorkOrder(slug, projectId, {
				card_ids: [...cardIds], destination_id: destination, mode, preview: false,
				confirm_overrun: confirmed, reason: reason.trim()
			});
			open = false;
			onTransferred(result);
		} catch (reason) {
			const refused = reason as { error?: { code?: string }; plan?: WorkOrderTransferPlan };
			if (refused?.error?.code === 'WORK_ORDER_OVERRUN' && refused.plan) {
				// The destination changed since the preview: show the new overrun.
				plan = refused.plan;
				confirmed = false;
			} else {
				error = transferError(reason as { status?: number });
			}
		} finally {
			pending = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="settings-dialog max-h-[85dvh] overflow-y-auto sm:max-w-2xl">
		<Dialog.Header>
			<Dialog.Title>{m['work_order_transfer.title']()}</Dialog.Title>
			<Dialog.Description>{m['work_order_transfer.description']({ n: cardIds.length })}</Dialog.Description>
		</Dialog.Header>
		<form class="space-y-4 text-sm" onsubmit={submit}>
			<div class="space-y-1">
				<Label for="{ids}-destination">{m['work_order_transfer.destination']()}</Label>
				<SelectField id="{ids}-destination" aria-label={m['work_order_transfer.destination']()} {options}
					bind:value={destination} placeholder={m['card_work_order.choose']()} disabled={loading || pending} />
				{#if !loading && !options.length}
					<p class="text-muted-foreground">{m['work_order_transfer.no_destination']()}</p>
				{/if}
			</div>
			<fieldset class="space-y-2">
				<legend class="font-medium">{m['work_order_transfer.mode']()}</legend>
				<RadioGroup.Root bind:value={mode} disabled={pending}>
					<div class="flex items-start gap-2">
						<RadioGroup.Item value="remaining" id="{ids}-remaining" aria-describedby="{ids}-remaining-help" />
						<div>
							<Label for="{ids}-remaining">{m['work_order_transfer.mode_remaining']()}</Label>
							<p id="{ids}-remaining-help" class="text-muted-foreground">{m['work_order_transfer.mode_remaining_help']()}</p>
						</div>
					</div>
					<div class="flex items-start gap-2">
						<RadioGroup.Item value="unbilled" id="{ids}-unbilled" aria-describedby="{ids}-unbilled-help" />
						<div>
							<Label for="{ids}-unbilled">{m['work_order_transfer.mode_unbilled']()}</Label>
							<p id="{ids}-unbilled-help" class="text-muted-foreground">{m['work_order_transfer.mode_unbilled_help']()}</p>
						</div>
					</div>
				</RadioGroup.Root>
			</fieldset>

			{#if error}<p role="alert" class="text-destructive">{error}</p>{/if}
			{#if plan}
				<Table.Root aria-label={m['work_order_transfer.preview']()}>
					<Table.Header>
						<Table.Row>
							<Table.Head>{m['work_order_transfer.card']()}</Table.Head>
							<Table.Head>{m['work_order_transfer.from']()}</Table.Head>
							<Table.Head class="text-right">{m['work_order_transfer.moved']()}</Table.Head>
							<Table.Head class="text-right">{m['work_order_transfer.kept']()}</Table.Head>
							<Table.Head class="text-right">{m['work_order_transfer.planned']()}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each plan.cards as card (card.card_id)}
							<Table.Row>
								<Table.Cell><span class="font-medium">{card.identifier}</span> <span class="text-muted-foreground">{card.title}</span></Table.Cell>
								<Table.Cell>{card.source?.code ?? m['card_work_order.none']()}</Table.Cell>
								<Table.Cell class="text-right">{formatBudgetHours(card.transferred_minutes)}</Table.Cell>
								<Table.Cell class="text-right">{formatBudgetHours(card.retained_minutes)}</Table.Cell>
								<Table.Cell class="text-right">{formatBudgetHours(card.remaining_minutes)}</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
					<Table.Footer>
						<Table.Row>
							<Table.Cell colspan={2}>{m['work_order_transfer.total']({ code: plan.destination.code })}</Table.Cell>
							<Table.Cell class="text-right">{formatBudgetHours(plan.transferred_minutes)}</Table.Cell>
							<Table.Cell class="text-right">{formatBudgetHours(plan.retained_minutes)}</Table.Cell>
							<Table.Cell class="text-right">{formatBudgetHours(plan.remaining_minutes)}</Table.Cell>
						</Table.Row>
					</Table.Footer>
				</Table.Root>
				{#if plan.skipped?.length}
					<Alert.Root role="status">
						<Alert.Title>{m['work_order_transfer.skipped']({ code: plan.destination.code, n: plan.skipped.length })}</Alert.Title>
						<Alert.Description>
							<ul>
								{#each plan.skipped as card (card.card_id)}
									<li><span class="font-medium">{card.identifier}</span> {card.title}</li>
								{/each}
							</ul>
						</Alert.Description>
					</Alert.Root>
				{/if}
				{#if needsConfirmation}
					<Alert.Root variant="destructive" role="alert">
						<Alert.Title>{m['work_order_transfer.overrun_title']()}</Alert.Title>
						<Alert.Description>
							{m['work_order_transfer.overrun']({
								code: plan.destination.code,
								commitment: formatBudgetHours(plan.commitment_minutes),
								available: formatBudgetHours(plan.available_minutes ?? 0),
								overrun: formatBudgetHours(plan.overrun_minutes)
							})}
						</Alert.Description>
					</Alert.Root>
					<div class="flex items-center gap-2">
						<Checkbox id="{ids}-confirm" bind:checked={confirmed} disabled={pending} />
						<Label for="{ids}-confirm">{m['work_order_transfer.confirm_overrun']({ overrun: formatBudgetHours(plan.overrun_minutes) })}</Label>
					</div>
				{/if}
			{/if}

			<div class="space-y-1">
				<Label for="{ids}-reason">{m['work_order_transfer.reason']()}</Label>
				<Textarea id="{ids}-reason" bind:value={reason} maxlength={2000} disabled={pending} />
			</div>
			<Dialog.Footer>
				<Button type="button" variant="outline" onclick={() => (open = false)}>{m['common.cancel']()}</Button>
				<Button type="submit" disabled={!plan || pending || (needsConfirmation && !confirmed)}>
					{m['work_order_transfer.submit']()}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
