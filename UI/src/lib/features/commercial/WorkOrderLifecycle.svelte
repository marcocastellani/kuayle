<script lang="ts">
	import { onDestroy } from 'svelte';
	import HistoryIcon from '@lucide/svelte/icons/history';
	import {
		deleteWorkOrderDraft,
		getWorkOrderStatusHistory,
		setWorkOrderStatus,
		type WorkOrder,
		type WorkOrderStatus,
		type WorkOrderStatusChange
	} from '$lib/api/work-orders';
	import * as AlertDialog from '$lib/components/ui/alert-dialog';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { getLocale, m } from '$lib/features/i18n/messages';
	import { workOrderStatusLabel } from './work-order-status';

	let { slug, order, onUpdated, onDeleted, onLostAccess }: {
		slug: string;
		order: WorkOrder;
		onUpdated: (order: WorkOrder) => void;
		onDeleted: (orderId: string) => void;
		onLostAccess: () => void;
	} = $props();

	let open = $state(false);
	let confirmingDelete = $state(false);
	let pending = $state(false);
	let history = $state<WorkOrderStatusChange[]>([]);
	let loadingHistory = $state(true);
	let historyError = $state(false);
	let mutationError = $state('');
	let historyRequest: AbortController | undefined;

	const date = new Intl.DateTimeFormat(getLocale(), { dateStyle: 'medium', timeStyle: 'short' });
	const actions: Record<WorkOrderStatus, { status: WorkOrderStatus; label: () => string }[]> = {
		draft: [{ status: 'active', label: m['work_orders.lifecycle.activate'] }],
		active: [
			{ status: 'suspended', label: m['work_orders.lifecycle.suspend'] },
			{ status: 'closed', label: m['work_orders.lifecycle.close'] }
		],
		suspended: [
			{ status: 'active', label: m['work_orders.lifecycle.resume'] },
			{ status: 'closed', label: m['work_orders.lifecycle.close'] }
		],
		closed: [{ status: 'active', label: m['work_orders.lifecycle.reopen'] }]
	};

	async function loadHistory() {
		historyRequest?.abort();
		const request = new AbortController();
		historyRequest = request;
		loadingHistory = true;
		historyError = false;
		try {
			const entries = await getWorkOrderStatusHistory(slug, order.id, request.signal);
			if (!request.signal.aborted) history = entries.toReversed();
		} catch (error) {
			if (!request.signal.aborted) {
				if (accessLost(error)) onLostAccess();
				else historyError = true;
			}
		} finally {
			if (!request.signal.aborted) loadingHistory = false;
		}
	}

	function onOpenChange(value: boolean) {
		if (value) {
			mutationError = '';
			void loadHistory();
		} else {
			historyRequest?.abort();
		}
	}

	onDestroy(() => historyRequest?.abort());

	function accessLost(reason: unknown) {
		const status = (reason as { status?: number } | null)?.status;
		return status === 401 || status === 403 || status === 404;
	}

	async function mutate(action: WorkOrderStatus | 'delete') {
		if (pending) return;
		pending = true;
		mutationError = '';
		try {
			if (action === 'delete') {
				await deleteWorkOrderDraft(slug, order.id);
				confirmingDelete = false;
				open = false;
				onDeleted(order.id);
			} else {
				onUpdated(await setWorkOrderStatus(slug, order.id, action));
				void loadHistory();
			}
		} catch (error) {
			confirmingDelete = false;
			if (accessLost(error)) {
				onLostAccess();
			} else {
				const code = (error as { error?: { code?: string } } | null)?.error?.code;
				mutationError = code === 'WORK_ORDER_HAS_MOVEMENTS'
					? m['work_orders.lifecycle.delete_conflict']()
					: m['work_orders.lifecycle.update_failed']();
			}
		} finally {
			pending = false;
		}
	}
</script>

<Dialog.Root bind:open onOpenChange={onOpenChange}>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="ghost"
				size="icon-sm"
				aria-label={m['work_orders.lifecycle.trigger']({ code: order.code })}
				title={m['work_orders.lifecycle.title']()}
			>
				<HistoryIcon aria-hidden="true" />
			</Button>
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Content
		class="top-[5dvh] flex max-h-[90dvh] flex-col overflow-hidden"
		showCloseButton={!pending}
		interactOutsideBehavior={pending ? 'ignore' : 'close'}
		escapeKeydownBehavior={pending ? 'ignore' : 'close'}
	>
		<Dialog.Header class="pr-7">
			<Dialog.Title>{m['work_orders.lifecycle.title']()}</Dialog.Title>
			<Dialog.Description aria-live="polite">
				{order.code} · {workOrderStatusLabel(order.status)}
			</Dialog.Description>
		</Dialog.Header>
		{#if order.can_manage_status}
			<div class="flex flex-wrap gap-2 mobile-touch-targets" aria-busy={pending}>
				{#each actions[order.status] as action (action.status)}
					<Button variant="outline" disabled={pending} onclick={() => mutate(action.status)}>
						{action.label()}
					</Button>
				{/each}
				{#if order.status === 'draft'}
					<AlertDialog.Root bind:open={confirmingDelete}>
						<AlertDialog.Trigger>
							{#snippet child({ props })}
								<Button {...props} variant="destructive" disabled={pending}>
									{m['work_orders.lifecycle.delete']()}
								</Button>
							{/snippet}
						</AlertDialog.Trigger>
						<AlertDialog.Content
							interactOutsideBehavior={pending ? 'ignore' : 'close'}
							escapeKeydownBehavior={pending ? 'ignore' : 'close'}
						>
							<AlertDialog.Header>
								<AlertDialog.Title>{m['work_orders.lifecycle.delete']()}</AlertDialog.Title>
								<AlertDialog.Description>
									{m['work_orders.lifecycle.delete_confirm']({ code: order.code })}
								</AlertDialog.Description>
							</AlertDialog.Header>
							<AlertDialog.Footer class="mobile-touch-targets">
								<AlertDialog.Cancel disabled={pending}>{m['common.cancel']()}</AlertDialog.Cancel>
								<Button variant="destructive" disabled={pending} onclick={() => mutate('delete')}>
									{m['work_orders.lifecycle.delete_now']()}
								</Button>
							</AlertDialog.Footer>
						</AlertDialog.Content>
					</AlertDialog.Root>
				{/if}
			</div>
		{/if}
		{#if mutationError}
			<p role="alert" class="text-destructive">{mutationError}</p>
		{/if}
		{#if loadingHistory}
			<p role="status" class="text-muted-foreground">{m['common.loading']()}</p>
		{:else if historyError}
			<div class="space-y-2 mobile-touch-targets">
				<p role="alert" class="text-destructive">{m['work_orders.lifecycle.history_failed']()}</p>
				<Button variant="outline" onclick={loadHistory}>{m['scopedIssues.retry']()}</Button>
			</div>
		{:else if history.length === 0}
			<p class="text-muted-foreground">{m['work_orders.lifecycle.empty']()}</p>
		{:else}
			<ol class="min-h-0 divide-y overflow-y-auto" aria-label={m['work_orders.lifecycle.history']()}>
				{#each history as event}
					<li class="py-2">
						<p>{workOrderStatusLabel(event.previous_status)} → {workOrderStatusLabel(event.status)}</p>
						<div class="text-xs text-muted-foreground">
							{#if event.actor_name}<span>{event.actor_name} · </span>{/if}
							<time datetime={event.changed_at}>{date.format(new Date(event.changed_at))}</time>
						</div>
					</li>
				{/each}
			</ol>
		{/if}
	</Dialog.Content>
</Dialog.Root>
