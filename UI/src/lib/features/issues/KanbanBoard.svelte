<script lang="ts">
	import { untrack } from 'svelte';
	import { cardWorkOrderIndicators, type WorkOrderReference } from '$lib/api/card-work-order';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import { Button } from '$lib/components/ui/button';
	import { appToast } from '$lib/features/toast/toast';
	import { m } from '$lib/features/i18n/messages';
	import type { Issue, RelationType } from '$lib/types/issue';
	import type { TeamStatus } from '$lib/types/team-status';
	import type { WorkspaceMember } from '$lib/types/workspace';
	import type { Project } from '$lib/types/project';
	import type { Cycle } from '$lib/types/cycle';
	import type { Label } from '$lib/types/label';
	import KanbanColumn from './KanbanColumn.svelte';
	import { issuesState } from './issues.state.svelte';
	import { teamStatusesState } from './team-statuses.state.svelte';

	let {
		issuesByStatus,
		slug = '',
		members = [],
		labels = [],
		projects = [],
		cycles = [],
		membershipClearValue = null,
		readOnly = false,
		restrictToTeam = false,
		accessibleRow = false,
		canDeleteIssue,
		onremove,
		removeLabel,
		onchanged,
		onaddrelation,
		onissueclick
	}: {
		issuesByStatus: Record<string, Issue[]>;
		slug?: string;
		members?: WorkspaceMember[];
		labels?: Label[];
		projects?: Project[];
		cycles?: Cycle[];
		readOnly?: boolean;
		membershipClearValue?: '' | null;
		restrictToTeam?: boolean;
		accessibleRow?: boolean;
		canDeleteIssue?: (issue: Issue) => boolean;
		onremove?: (issue: Issue) => void;
		removeLabel?: string;
		onchanged?: () => void;
		onaddrelation?: (issue: Issue, type: RelationType) => void;
		onissueclick: (issue: Issue) => void;
	} = $props();

	let workOrders = $state<Map<string, WorkOrderReference | null>>(new Map());
	let customer = $state('all');
	let workOrder = $state('all');
	let workStatus = $state<'all' | 'unassigned' | 'suspended' | 'closed'>('all');
	const hasWorkOrderFilter = $derived(customer !== 'all' || workOrder !== 'all' || workStatus !== 'all');
	const cardIds = $derived([...new Set(Object.values(issuesByStatus).flatMap((column) => column.map((issue) => issue.id)))]);
	const boardColumns = $derived.by(() => {
		if (!hasWorkOrderFilter) return issuesByStatus;
		return Object.fromEntries(Object.entries(issuesByStatus).map(([status, column]) => [
			status, column.filter((issue) => {
				const order = workOrders.get(issue.id);
				if (order === undefined || (customer !== 'all' && order?.client_id !== customer) ||
					(workOrder !== 'all' && order?.id !== workOrder)) return false;
				return workStatus === 'all' || (workStatus === 'unassigned' ? order === null : order?.status === workStatus);
			})
		]));
	});
	const filterOptions = $derived.by(() => {
		const customers = new Map<string, string>();
		const orders = new Map<string, string>();
		for (const order of workOrders.values()) {
			if (!order) continue;
			if (order.client_id) customers.set(order.client_id, order.client_name);
			orders.set(order.id, order.code);
		}
		const asOptions = (items: Map<string, string>) => [...items]
			.map(([value, label]) => ({ value, label }))
			.sort((a, b) => a.label.localeCompare(b.label));
		return { customers: asOptions(customers), orders: asOptions(orders) };
	});
	let available = $state(false);

	$effect(() => {
		const ids = cardIds;
		const workspace = slug;
		const request = new AbortController();
		if (workspace && ids.length) {
			void cardWorkOrderIndicators(workspace, ids, request.signal).then((orders) => {
				if (request.signal.aborted) return;
				workOrders = orders;
				available = true;
			}).catch(() => {
				if (request.signal.aborted) return;
				workOrders = new Map();
				available = false;
				customer = workOrder = 'all';
				workStatus = 'all';
			});
		} else {
			workOrders = new Map();
			available = false;
		}
		return () => request.abort();
	});

	$effect(() => {
		if (hasWorkOrderFilter && issuesState.hasMore && !issuesState.loadingMore) {
			void untrack(() => issuesState.loadMore());
		}
	});

	// Local mutable copy for drag state
	let localByStatus = $state<Record<string, Issue[]>>({});

	$effect(() => {
		const copy: Record<string, Issue[]> = {};
		for (const ts of teamStatusesState.statusOrder) {
			copy[ts.id] = [...(boardColumns[ts.id] ?? [])];
		}
		localByStatus = copy;
	});

	function handleConsider(statusId: string, items: Issue[]) {
		localByStatus[statusId] = items;
	}

	function handleFinalize(statusId: string, items: Issue[]) {
		if (readOnly) return;
		localByStatus[statusId] = items;

		const updates: Promise<unknown>[] = [];
		// Detect moved issues and update
		for (let i = 0; i < items.length; i++) {
			const issue = items[i];
			const originalStatusId = issue.status_id ?? issue.status;
			if (originalStatusId !== statusId) {
				// Cross-column move: update status_id
				const sortOrder = calculateSortOrder(items, i);
				updates.push(issuesState.update(slug, issue.identifier, { status_id: statusId, sort_order: sortOrder }));
			} else {
				// Same column reorder: check if position changed
				const originalItems = boardColumns[statusId] ?? [];
				const originalIdx = originalItems.findIndex((it) => it.id === issue.id);
				if (originalIdx !== i) {
					const sortOrder = calculateSortOrder(items, i);
					updates.push(issuesState.update(slug, issue.identifier, { sort_order: sortOrder }));
				}
			}
		}
		if (onchanged) {
			void Promise.all(updates)
				.then(onchanged)
				.catch((error) => {
					appToast.apiError(error, m['common.toast.failed_move_issue']());
					onchanged?.();
				});
		}
	}

	function calculateSortOrder(items: Issue[], index: number): number {
		const prev = index > 0 ? items[index - 1].sort_order : undefined;
		const next = index < items.length - 1 ? items[index + 1].sort_order : undefined;
		if (prev !== undefined && next !== undefined) return (prev + next) / 2;
		if (prev !== undefined) return prev + 1000;
		if (next !== undefined) return next - 1000;
		return 0;
	}
</script>

<div class="flex h-full min-h-0 flex-col">
	{#if available}
		<div class="flex shrink-0 flex-wrap gap-2 px-4 pt-3 mobile-touch-targets" aria-label={m['work_orders.filters']()}>
			<SelectField aria-label={m['work_orders.board.customer']()} bind:value={customer} options={[
				{ value: 'all', label: m['work_orders.board.all_customers']() }, ...filterOptions.customers
			]} />
			<SelectField aria-label={m['work_orders.board.work_order']()} bind:value={workOrder} options={[
				{ value: 'all', label: m['work_orders.all']() }, ...filterOptions.orders
			]} />
			<SelectField aria-label={m['work_orders.board.status']()} bind:value={workStatus} options={[
				{ value: 'all', label: m['work_orders.all_statuses']() },
				{ value: 'unassigned', label: m['card_work_order.none']() },
				{ value: 'suspended', label: m['work_orders.suspended']() },
				{ value: 'closed', label: m['work_orders.closed']() }
			]} />
			{#if issuesState.hasMore}
				<Button variant="outline" type="button" disabled={issuesState.loadingMore} onclick={() => issuesState.loadMore()}>
					{issuesState.loadingMore ? m['common.loading']() : m['issuePicker.load_more']()}
				</Button>
			{/if}
		</div>
	{/if}
	<div class="flex min-h-0 flex-1 gap-4 overflow-x-auto p-4">
	{#each teamStatusesState.statusOrder as ts (ts.id)}
		<KanbanColumn
			statusId={ts.id}
			teamStatus={ts}
			issues={localByStatus[ts.id] ?? []}
			{slug}
			{members}
			{labels}
			{projects}
			{cycles}
			{workOrders}
			{readOnly}
			{membershipClearValue}
			{restrictToTeam}
			{accessibleRow}
			{canDeleteIssue}
			{onremove}
			{removeLabel}
			{onchanged}
			{onaddrelation}
			{onissueclick}
			onconsider={handleConsider}
			onfinalize={handleFinalize}
		/>
	{/each}
</div>
</div>
