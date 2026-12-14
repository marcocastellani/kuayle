<script lang="ts">
	import { tick, untrack } from 'svelte';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import { replaceState } from '$app/navigation';
	import { page } from '$app/state';
	import { commercialAccess } from '$lib/api/commercial';
	import { getPreferences, updatePreferences, type WorkOrderListPreferences } from '$lib/api/preferences';
	import { listProjects } from '$lib/api/projects';
	import { exportWorkOrders, listWorkOrders, listWorkOrderSelection, workOrderQueryParams, type WorkOrder, type WorkOrderListQuery, type WorkOrderQuickCounts, type WorkOrderQuickFilter } from '$lib/api/work-orders';
	import SidebarToggle from '$lib/components/layout/SidebarToggle.svelte';
	import PageTitle from '$lib/components/shared/PageTitle.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import * as Collapsible from '$lib/components/ui/collapsible';
	import * as Pagination from '$lib/components/ui/pagination';
	import { m, getLocale } from '$lib/features/i18n/messages';
	import type { Project } from '$lib/types/project';
	import ProjectBudgetPanel from './ProjectBudgetPanel.svelte';
	import WorkOrderBudgetDialog from './WorkOrderBudgetDialog.svelte';
	import WorkOrderForm from './WorkOrderForm.svelte';
	import WorkOrderBudgetProgress from './WorkOrderBudgetProgress.svelte';
	import WorkOrderFilters from './WorkOrderFilters.svelte';
	import WorkOrderTotals from './WorkOrderTotals.svelte';
	import { formatBudgetHours } from './work-order-budget-format';
	import { groupWorkOrders, readWorkOrderFilters, workOrderBillingLabels, workOrderFilterKeys, workOrderTotals, workOrderColumns, workOrderColumnLabel, type WorkOrderColumn, type WorkOrderGroupBy } from './work-order-list';
	import WorkOrderLifecycle from './WorkOrderLifecycle.svelte';
	import { workOrderStatusLabel } from './work-order-status';

	let { slug, projectId }: { slug: string; projectId: string } = $props();

	let orders = $state<WorkOrder[]>([]);
	let quickCounts = $state<WorkOrderQuickCounts>();
	let lastLoadedQuery: string | undefined;
	const quickFilters: { id: 'all' | WorkOrderQuickFilter; label: string }[] = [
		{ id: 'all', label: m['work_orders.quick_all']() },
		{ id: 'active', label: m['work_orders.quick_active']() },
		{ id: 'attention', label: m['work_orders.quick_attention']() },
		{ id: 'over_budget', label: m['work_orders.quick_over']() },
		{ id: 'suspended', label: m['work_orders.quick_suspended']() },
		{ id: 'closed', label: m['work_orders.quick_closed']() }
	];
	let projects = $state<Project[]>([]);
	let canCreate = $state(false);
	let loading = $state(true);
	let loadError = $state('');
	let accessError = $state('');
	let exporting = $state(false);
	const perPage = 25;
	const initialQuery = untrack(() => page.url.searchParams);
	let filters = $state<WorkOrderListQuery>(readWorkOrderFilters(initialQuery));
	let groupBy = $state<WorkOrderGroupBy>(initialQuery.get('group') === 'client' ? 'client' : 'none');
	let collapsedClients = $state(new Set<string>());
	let selectedColumns = $state<WorkOrderColumn[]>([...workOrderColumns]);
	let preferenceTimer: ReturnType<typeof setTimeout>;
	let preferenceWrites: Promise<unknown> = Promise.resolve();
	let initialPreferencesReady = false;
	let interacted = false;
	let canReadAmount = $state(false);
	let billingStatuses = $state<string[]>([]);
	const permittedColumns = $derived(workOrderColumns.filter((column) =>
		(column !== 'amount' || canReadAmount) && (column !== 'billing' || billingStatuses.length > 0)
	));
	const visibleColumns = $derived(new Set(selectedColumns.filter((column) => permittedColumns.includes(column))));
	let capabilitiesReady = $state(false);
	const activeFilters = $derived({
		...filters,
		sort: filters.sort === 'amount_desc' && !canReadAmount ? undefined : filters.sort,
		billing_status: billingStatuses.includes(filters.billing_status ?? '') ? filters.billing_status : undefined
	});
	let pageNumber = $state(Math.max(1, Number.parseInt(initialQuery.get('page') ?? '1', 10) || 1));
	let refreshRows = $state(0);
	const pageCount = $derived(Math.max(1, Math.ceil(orders.length / perPage)));
	const selectedPage = $derived(Math.min(pageNumber, pageCount));
	const visibleOrders = $derived(orders.slice((selectedPage - 1) * perPage, selectedPage * perPage));
	const totals = $derived(workOrderTotals(orders));
	const groups = $derived(groupWorkOrders(orders));
	const visibleGroups = $derived([...groupWorkOrders(visibleOrders).values()]);
	let refresh = $state(0);
	let budgetRevision = $state(0);
	let form = $state<{ projectId: string; orderId?: string }>();
	let formTrigger: HTMLElement | null = null;
	let pageHeading: HTMLHeadingElement;

	const projectNames = $derived(new Map(projects.map((project) => [project.id, project.name])));
	const projectName = $derived(projectNames.get(projectId));
	const currency = $derived(new Intl.NumberFormat(getLocale(), { style: 'currency', currency: 'EUR' }));

	$effect(() => {
		const workspace = slug;
		const scope = projectId;
		void refresh;
		let current = true;
		canCreate = false;
		canReadAmount = false;
		billingStatuses = [];
		capabilitiesReady = false;
		Promise.all([
			listProjects(workspace).catch(() => [] as Project[]),
			commercialAccess(workspace, scope).catch(() => null),
			listWorkOrders(workspace, scope).catch(() => [] as WorkOrder[]),
			initialPreferencesReady ? undefined : getPreferences().catch(() => undefined)
		]).then(([visibleProjects, access, visibleOrders, preferences]) => {
			if (!current) return;
			projects = visibleProjects;
			canCreate = !!scope && !!access?.rates_write;
			canReadAmount = !!access?.rates_read || (visibleOrders ?? []).some((order) => order.amount_cents != null);
			billingStatuses = [...new Set((visibleOrders ?? []).flatMap((order) => order.billing_status ? [order.billing_status] : []))].sort();
			initialPreferencesReady = true;
			const saved = preferences?.work_order_list;
			if (saved && !interacted) {
				const { columns, group_by, ...savedFilters } = saved;
				const configuredColumns = Array.isArray(columns) ? columns : workOrderColumns;
				selectedColumns = workOrderColumns.filter((column) => configuredColumns.includes(column));
				if (initialQuery.get('view') !== '1' && !workOrderFilterKeys.some((key) => initialQuery.has(key))) filters = savedFilters;
				if (!initialQuery.has('group')) groupBy = group_by;
			}

			capabilitiesReady = true;
		});
		return () => {
			current = false;
		};
	});

	$effect(() => {
		const workspace = slug;
		const scope = projectId;
		if (!capabilitiesReady) return;
		const query = activeFilters;
		void refresh;
		void refreshRows;
		let current = true;
		const queryKey = workOrderQueryParams(scope, query).toString();
		loading = lastLoadedQuery !== queryKey;
		loadError = '';
		if (query.from && query.to && query.from > query.to) {
			orders = [];
			loading = false;
			loadError = m['work_orders.invalid_period']();
			return;
		}
		const delay = setTimeout(() => {
			listWorkOrderSelection(workspace, scope, query)
				.then((selection) => {
					if (!current) return;
					lastLoadedQuery = queryKey;
					orders = selection.orders ?? [];
					quickCounts = selection.counts;
				})
				.catch((reason) => {
					if (!current) return;
					orders = [];
					loadError = reason?.status === 403 ? m['commercial.denied']() : m['commercial.load_error']();
				})
				.finally(() => {
					if (current) loading = false;
				});
		}, query.client || query.q ? 180 : 0);
		return () => {
			current = false;
			clearTimeout(delay);
		};
	});

	function rememberPosition() {
		const url = new URL(page.url.href);
		const params = workOrderQueryParams('', activeFilters);
		for (const key of workOrderFilterKeys) {
			const value = params.get(key);
			if (value) url.searchParams.set(key, value);
			else url.searchParams.delete(key);
		}
		if (pageNumber > 1) url.searchParams.set('page', String(pageNumber));
		else url.searchParams.delete('page');
		url.searchParams.set('group', groupBy);
		url.searchParams.set('view', '1');
		replaceState(url, page.state);
	}

	function saveListPreferences(debounce = false) {
		interacted = true;
		if (activeFilters.from && activeFilters.to && activeFilters.from > activeFilters.to) return;
		const value: WorkOrderListPreferences = { ...activeFilters, columns: [...selectedColumns], group_by: groupBy };
		clearTimeout(preferenceTimer);
		const persist = () => {
			preferenceWrites = preferenceWrites.then(() => updatePreferences({ work_order_list: value }))
				.catch(() => { accessError = m['commercial.save_error'](); });
		};
		if (debounce) preferenceTimer = setTimeout(persist, 250);
		else persist();
	}

	function setColumn(column: WorkOrderColumn, checked: boolean) {
		selectedColumns = checked ? [...new Set([...selectedColumns, column])] : selectedColumns.filter((item) => item !== column);
		saveListPreferences();
	}

	function updateFilters(fields: WorkOrderListQuery) {
		filters = { ...filters, ...fields };
		pageNumber = 1;
		rememberPosition();
		saveListPreferences(fields.client !== undefined || fields.q !== undefined);
	}

	function updateGrouping(group: WorkOrderGroupBy) {
		groupBy = group;
		rememberPosition();
		saveListPreferences();
	}

	async function downloadList() {
		if (exporting) return;
		exporting = true;
		accessError = '';
		try {
			const { blob, filename } = await exportWorkOrders(slug, projectId, activeFilters, visibleColumns, getLocale());
			const url = URL.createObjectURL(blob);
			const link = document.createElement('a');
			link.href = url;
			link.download = filename ?? 'work-orders.xlsx';
			link.click();
			setTimeout(() => URL.revokeObjectURL(url), 1000);
		} catch {
			accessError = m['work_orders.export_failed']();
		} finally {
			exporting = false;
		}
	}

	function setClientExpanded(id: string, expanded: boolean) {
		const next = new Set(collapsedClients);
		if (expanded) next.delete(id);
		else next.add(id);
		collapsedClients = next;
	}

	function turnPage(value: number) {
		pageNumber = value;
		rememberPosition();
	}

	function openEditor(event: MouseEvent, scope: string, orderId?: string) {
		accessError = '';
		formTrigger = event.currentTarget as HTMLElement;
		form = { projectId: scope, orderId };
	}

	function closeEditor() {
		const trigger = formTrigger;
		formTrigger = null;
		form = undefined;
		void tick().then(() => {
			if (trigger?.isConnected) trigger.focus();
		});
	}

	function saveOrder(order: WorkOrder) {
		budgetRevision += 1;
		orders = orders.some(({ id }) => id === order.id)
			? orders.map((existing) => (existing.id === order.id ? order : existing))
			: [...orders, order];
		closeEditor();
		refreshRows += 1;
	}

	function deleteOrder(orderId: string) {
		orders = orders.filter(({ id }) => id !== orderId);
		refreshRows += 1;
		void tick().then(() => pageHeading?.focus());
	}

	function refreshAccess() {
		closeEditor();
		accessError = m['commercial.denied']();
		orders = [];
		quickCounts = undefined;
		lastLoadedQuery = undefined;
		loading = true;
		refresh += 1;
	}

</script>

<PageTitle parts={[projectName || '', m['work_orders.title']()].filter(Boolean)} />

<div class="flex h-full min-h-0 min-w-0 flex-col">
	<header class="flex min-h-[49px] shrink-0 items-center gap-2 border-b px-3 sm:px-4">
		<SidebarToggle />
		<h1 bind:this={pageHeading} tabindex="-1" class="min-w-0 truncate text-sm font-medium">{m['work_orders.title']()}</h1>
		{#if projectName}
			<a href="/{slug}/projects/{projectId}" class="truncate text-sm text-muted-foreground hover:underline">
				{projectName}
			</a>
		{/if}
		<div class="ml-auto flex shrink-0 items-center gap-2 mobile-touch-targets">
			{#if projectId}
				<Button variant="ghost" size="sm" href="/{slug}/projects/work-orders">{m['work_orders.all']()}</Button>
			{/if}
			{#if canCreate}
				<Button size="sm" onclick={(event) => openEditor(event, projectId)}>{m['work_orders.create']()}</Button>
			{/if}
		</div>
	</header>

	<div class="min-h-0 flex-1 overflow-y-auto px-3 sm:px-4">
		{#if accessError}
			<p role="alert" class="py-3 text-sm text-destructive">{accessError}</p>
		{/if}
		<WorkOrderFilters
			query={activeFilters}
			{groupBy}
			{canReadAmount}
			{billingStatuses}
			onQuery={updateFilters}
			onGroup={updateGrouping}
		/>
		{#if quickCounts}
			<div role="group" aria-label={m['work_orders.quick_filters']()} class="mobile-touch-targets flex flex-wrap gap-2 pt-3">
				{#each quickFilters as filter (filter.id)}
					{@const selected = (filters.quick ?? 'all') === filter.id}
					<Button
						variant={selected ? 'default' : 'outline'}
						size="sm"
						aria-pressed={selected}
						onclick={() => updateFilters({ quick: filter.id === 'all' ? undefined : filter.id })}
					>
						{filter.label}
						<span class="font-normal tabular-nums">{quickCounts[filter.id]}</span>
					</Button>
				{/each}
			</div>
		{/if}
		<div class="flex flex-wrap justify-end gap-2 pt-2 mobile-touch-targets">
			<Button variant="outline" size="sm" disabled={exporting || loading || !!loadError} onclick={downloadList}>
				{m['work_orders.export']()}
			</Button>
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<Button {...props} variant="outline" size="sm">{m['work_orders.columns']()}</Button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end">
					{#each permittedColumns as column (column)}
						<DropdownMenu.CheckboxItem checked={visibleColumns.has(column)} onCheckedChange={(checked) => setColumn(column, checked)}>
							{workOrderColumnLabel(column)}
						</DropdownMenu.CheckboxItem>
					{/each}
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		</div>
		{#if projectId && !loadError}
			<div class="pt-3"><ProjectBudgetPanel {slug} project={projectId} revision={budgetRevision} /></div>
		{/if}
		{#if loading}
			<p role="status" class="py-3 text-sm text-muted-foreground">{m['common.loading']()}</p>
		{:else if loadError}
			<div class="space-y-2 py-3">
				<p role="alert" class="text-sm text-destructive">{loadError}</p>
				<Button variant="outline" size="sm" onclick={() => { accessError = ''; refresh += 1; }}>
					{m['scopedIssues.retry']()}
				</Button>
			</div>
		{:else if orders.length === 0}
			<p class="py-3 text-sm text-muted-foreground">{m['work_orders.empty']()}</p>
		{:else}
			<div class="border-b py-3" role="status"><WorkOrderTotals {...totals} /></div>
			{#if groupBy === 'client'}
				{#each visibleGroups as group (group.id)}
					{@const customerTotals = workOrderTotals(groups.get(group.id)?.rows ?? [])}
					<Collapsible.Root
						open={!collapsedClients.has(group.id)}
						onOpenChange={(open) => setClientExpanded(group.id, open)}
						class="border-b"
					>
						<Collapsible.Trigger>
							{#snippet child({ props })}
								<Button {...props} variant="plain" class="flex w-full flex-wrap items-center gap-2 py-3 text-left">
									<ChevronDown aria-hidden="true" size={16} class={collapsedClients.has(group.id) ? '-rotate-90' : ''} />
									<span class="text-sm font-medium">{group.name}</span>
									<WorkOrderTotals {...customerTotals} />
								</Button>
							{/snippet}
						</Collapsible.Trigger>
						<Collapsible.Content>{@render orderRows(group.rows)}</Collapsible.Content>
					</Collapsible.Root>
				{/each}
			{:else}
				{@render orderRows(visibleOrders)}
			{/if}
			{#if pageCount > 1}
				<Pagination.Root
					count={orders.length}
					{perPage}
					page={selectedPage}
					onPageChange={turnPage}
					aria-label={m['work_orders.pagination']()}
					class="mobile-touch-targets justify-start py-2"
				>
					<Pagination.Content>
						<Pagination.Item>
							<Pagination.PrevButton aria-label={m['work_orders.previous']()}>{m['work_orders.previous']()}</Pagination.PrevButton>
						</Pagination.Item>
						<Pagination.Item>
							<span class="px-2 text-sm text-muted-foreground" aria-live="polite">
								{m['work_orders.page']({ page: selectedPage, total: pageCount })}
							</span>
						</Pagination.Item>
						<Pagination.Item>
							<Pagination.NextButton aria-label={m['work_orders.next']()}>{m['work_orders.next']()}</Pagination.NextButton>
						</Pagination.Item>
					</Pagination.Content>
				</Pagination.Root>
			{/if}
		{/if}
	</div>
</div>

{#if form}
	<WorkOrderForm
		{slug}
		projectId={form.projectId}
		orderId={form.orderId}
		onSaved={saveOrder}
		onClose={closeEditor}
		onLostAccess={refreshAccess}
	/>
{/if}

{#snippet orderRows(rows: WorkOrder[])}
<ul class="divide-y" aria-label={m['work_orders.title']()}>
	{#each rows as order (order.id)}
		<li class="flex flex-wrap items-start justify-between gap-3 py-3 sm:flex-nowrap">
			<div class="min-w-0 flex-1 space-y-1">
				<div class="flex flex-wrap items-center gap-2">
					<a
						href={'/' + slug + '/projects/work-orders/' + order.id + page.url.search}
						class="text-sm font-medium break-all hover:underline"
					>{order.code}</a>
					<Badge variant="outline">{workOrderStatusLabel(order.status)}</Badge>
				</div>
				{#if visibleColumns.has('description')}<p class="text-sm break-words">{order.description}</p>{/if}
				<p class="text-xs text-muted-foreground break-words">{order.client_name || m['work_orders.internal']()}</p>
				{#if visibleColumns.has('due_on') && order.due_on}
					<p class="text-xs text-muted-foreground">{m['issue.due_date']()} · {order.due_on}</p>
				{/if}
				{#if visibleColumns.has('progress') && order.consumed_minutes != null}
					<WorkOrderBudgetProgress consumed={order.consumed_minutes} budget={order.budget_minutes ?? null} status={order.budget_status} />
				{/if}
				{#if visibleColumns.has('planned') && order.planned_minutes != null}
					<p class="text-xs text-muted-foreground">{m['work_orders.planned']()} · {formatBudgetHours(order.planned_minutes)}</p>
					{#if order.forecast_overrun_minutes}
						<p class="text-xs text-[var(--color-warning)]">{m['work_orders.forecast_overrun']({ hours: formatBudgetHours(order.forecast_overrun_minutes) })}</p>
					{/if}
				{/if}
				{#if visibleColumns.has('available') && order.available_minutes != null}
					<p class="text-xs text-muted-foreground">{m['work_orders.available']()} · {formatBudgetHours(order.available_minutes)}</p>
				{/if}
				{#if visibleColumns.has('billing') && order.billing_status}
					<p class="text-xs text-muted-foreground">{m['work_orders.billing']()} · {workOrderBillingLabels(order.billing_status)}</p>
				{/if}
				{#if visibleColumns.has('project') && !projectId && (order.project_name || projectNames.has(order.project_id))}
					<a
						href="/{slug}/projects/work-orders?project={order.project_id}"
						class="text-xs text-muted-foreground hover:underline"
					>
						{order.project_name || projectNames.get(order.project_id)}
					</a>
				{/if}
			</div>
			<div class="flex shrink-0 flex-wrap items-center gap-2 mobile-touch-targets">
				<div class="text-right text-xs text-muted-foreground">
					{#if visibleColumns.has('model')}<div>{order.model === 'fixed' ? m['commercial.fixed']() : order.model === 'hourly' ? m['commercial.hourly']() : m['work_orders.internal']()}</div>{/if}
					{#if visibleColumns.has('amount') && order.amount_cents != null}<div>{currency.format(order.amount_cents / 100)}</div>{/if}
				</div>
				<WorkOrderLifecycle
					{slug}
					{order}
					onUpdated={saveOrder}
					onDeleted={deleteOrder}
					onLostAccess={refreshAccess}
				/>
				<WorkOrderBudgetDialog
					{slug}
					order={order.id}
					code={order.code}
					onUpdate={(minutes) => {
						orders = orders.map((existing) => existing.id === order.id ? { ...existing, budget_minutes: minutes } : existing);
						budgetRevision += 1;
						refreshRows += 1;
					}}
				/>
				{#if order.can_edit}
					<Button
						variant="outline"
						size="sm"
						aria-label={m['work_orders.edit_order']({ code: order.code })}
						onclick={(event) => openEditor(event, order.project_id, order.id)}
					>{m['common.edit']()}</Button>
				{/if}
			</div>
		</li>
	{/each}
</ul>
{/snippet}
