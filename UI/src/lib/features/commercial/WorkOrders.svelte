<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { replaceState } from '$app/navigation';
	import { page } from '$app/state';
	import { commercialAccess } from '$lib/api/commercial';
	import { listProjects } from '$lib/api/projects';
	import { listWorkOrders, type WorkOrder } from '$lib/api/work-orders';
	import SidebarToggle from '$lib/components/layout/SidebarToggle.svelte';
	import PageTitle from '$lib/components/shared/PageTitle.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import * as Pagination from '$lib/components/ui/pagination';
	import { m, getLocale } from '$lib/features/i18n/messages';
	import type { Project } from '$lib/types/project';
	import ProjectBudgetPanel from './ProjectBudgetPanel.svelte';
	import WorkOrderBudgetDialog from './WorkOrderBudgetDialog.svelte';
	import WorkOrderForm from './WorkOrderForm.svelte';
	import WorkOrderLifecycle from './WorkOrderLifecycle.svelte';
	import { workOrderStatusLabel } from './work-order-status';

	let { slug, projectId }: { slug: string; projectId: string } = $props();

	let orders = $state<WorkOrder[]>([]);
	let projects = $state<Project[]>([]);
	let canCreate = $state(false);
	let loading = $state(true);
	let loadError = $state('');
	let accessError = $state('');
	const perPage = 25;
	const initialQuery = untrack(() => page.url.searchParams);
	let clientQuery = $state(initialQuery.get('client') ?? '');
	let orderQuery = $state(initialQuery.get('q') ?? '');
	let pageNumber = $state(Math.max(1, Number.parseInt(initialQuery.get('page') ?? '1', 10) || 1));
	let refreshRows = $state(0);
	const pageCount = $derived(Math.max(1, Math.ceil(orders.length / perPage)));
	const selectedPage = $derived(Math.min(pageNumber, pageCount));
	const visibleOrders = $derived(orders.slice((selectedPage - 1) * perPage, selectedPage * perPage));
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
		Promise.all([
			listProjects(workspace).catch(() => [] as Project[]),
			scope ? commercialAccess(workspace, scope).catch(() => null) : null
		]).then(([visibleProjects, access]) => {
			if (!current) return;
			projects = visibleProjects;
			canCreate = !!access?.rates_write;
		});
		return () => {
			current = false;
		};
	});

	$effect(() => {
		const workspace = slug;
		const scope = projectId;
		const filters = { client: clientQuery, q: orderQuery };
		void refresh;
		void refreshRows;
		let current = true;
		loading = true;
		loadError = '';
		const delay = setTimeout(() => {
			listWorkOrders(workspace, scope, filters)
				.then((items) => {
					if (current) orders = items ?? [];
				})
				.catch((reason) => {
					if (!current) return;
					orders = [];
					loadError = reason?.status === 403 ? m['commercial.denied']() : m['commercial.load_error']();
				})
				.finally(() => {
					if (current) loading = false;
				});
		}, filters.client || filters.q ? 180 : 0);
		return () => {
			current = false;
			clearTimeout(delay);
		};
	});

	function rememberPosition() {
		const url = new URL(page.url.href);
		for (const [key, value] of Object.entries({ client: clientQuery, q: orderQuery, page: pageNumber > 1 ? String(pageNumber) : '' })) {
			if (value) url.searchParams.set(key, value);
			else url.searchParams.delete(key);
		}
		replaceState(url, page.state);
	}

	function updateSearch(key: 'client' | 'q', value: string) {
		if (key === 'client') clientQuery = value;
		else orderQuery = value;
		pageNumber = 1;
		rememberPosition();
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
		if (clientQuery || orderQuery) refreshRows += 1;
	}

	function deleteOrder(orderId: string) {
		orders = orders.filter(({ id }) => id !== orderId);
		void tick().then(() => pageHeading?.focus());
	}

	function refreshAccess() {
		closeEditor();
		accessError = m['commercial.denied']();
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
		<div class="mobile-touch-targets grid gap-3 border-b py-3 sm:grid-cols-2">
			<div class="grid gap-1.5">
				<Label for="work-orders-search-client">{m['work_orders.search_client']()}</Label>
				<Input
					id="work-orders-search-client"
					type="search"
					maxlength={100}
					value={clientQuery}
					oninput={(event) => updateSearch('client', event.currentTarget.value)}
				/>
			</div>
			<div class="grid gap-1.5">
				<Label for="work-orders-search-order">{m['work_orders.search_order']()}</Label>
				<Input
					id="work-orders-search-order"
					type="search"
					maxlength={100}
					value={orderQuery}
					oninput={(event) => updateSearch('q', event.currentTarget.value)}
				/>
			</div>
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
			<ul class="divide-y">
				{#each visibleOrders as order (order.id)}
					<li class="flex flex-wrap items-start justify-between gap-3 py-3 sm:flex-nowrap">
						<div class="min-w-0 flex-1 space-y-1">
							<div class="flex flex-wrap items-center gap-2">
								<span class="text-sm font-medium break-all">{order.code}</span>
								<Badge variant="outline">{workOrderStatusLabel(order.status)}</Badge>
							</div>
							<p class="text-sm break-words">{order.description}</p>
							<p class="text-xs text-muted-foreground break-words">{order.client_name}</p>
							{#if !projectId && projectNames.has(order.project_id)}
								<a
									href="/{slug}/projects/work-orders?project={order.project_id}"
									class="text-xs text-muted-foreground hover:underline"
								>
									{projectNames.get(order.project_id)}
								</a>
							{/if}
						</div>
						<div class="flex shrink-0 flex-wrap items-center gap-2 mobile-touch-targets">
							{#if order.amount_cents !== undefined}
								<div class="text-right text-xs text-muted-foreground">
									<div>{order.model === 'fixed' ? m['commercial.fixed']() : m['commercial.hourly']()}</div>
									<div>{currency.format(order.amount_cents / 100)}</div>
								</div>
							{/if}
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
