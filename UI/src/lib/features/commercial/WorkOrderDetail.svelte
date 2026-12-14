<script lang="ts">
	import { getWorkOrderOverview, type WorkOrderAttachment, type WorkOrderOverview } from '$lib/api/work-order-overview';
	import type { WorkOrderModel, WorkOrderStatus } from '$lib/api/work-orders';
	import SidebarToggle from '$lib/components/layout/SidebarToggle.svelte';
	import PageTitle from '$lib/components/shared/PageTitle.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import * as Tabs from '$lib/components/ui/tabs';
	import { m, getLocale } from '$lib/features/i18n/messages';
	import BudgetMeter from './BudgetMeter.svelte';
	import { formatBudgetHours } from './work-order-budget-format';
	import WorkOrderActivities from './WorkOrderActivities.svelte';
	import WorkOrderActuals from './WorkOrderActuals.svelte';
	import WorkOrderEconomics from './WorkOrderEconomics.svelte';
	import WorkOrderDocuments from './WorkOrderDocuments.svelte';

	let { slug, orderId, listQuery }: { slug: string; orderId: string; listQuery: string } = $props();

	let overview = $state<WorkOrderOverview>();
	let error = $state('');
	let pending = $state(true);
	let activeTab = $state('overview');
	let refresh = $state(0);

	const list = $derived('/' + slug + '/projects/work-orders' + listQuery);
	const currency = $derived(new Intl.NumberFormat(getLocale(), { style: 'currency', currency: 'EUR' }));
	const dayFormat = $derived(new Intl.DateTimeFormat(getLocale(), { dateStyle: 'medium', timeZone: 'UTC' }));
	const timeFormat = $derived(new Intl.DateTimeFormat(getLocale(), { dateStyle: 'medium', timeStyle: 'short' }));

	$effect(() => {
		const workspace = slug;
		const workOrder = orderId;
		void refresh;
		let current = true;
		overview = undefined;
		error = '';
		pending = true;
		getWorkOrderOverview(workspace, workOrder)
			.then((result) => {
				if (current) overview = result;
			})
			.catch((reason: unknown) => {
				if (!current) return;
				const status = (reason as { status?: number } | null)?.status;
				error = status === 403 || status === 404 ? m['commercial.denied']() : m['commercial.load_error']();
			})
			.finally(() => {
				if (current) pending = false;
			});
		return () => { current = false; };
	});

	function addAttachment(attachment: WorkOrderAttachment) {
		if (overview?.attachments) {
			overview = { ...overview, attachments: [attachment, ...overview.attachments] };
		}
	}

	function statusLabel(status: WorkOrderStatus) {
		const labels = {
			draft: m['work_orders.draft'],
			active: m['work_orders.active'],
			suspended: m['work_orders.suspended'],
			closed: m['work_orders.closed']
		};
		return labels[status]();
	}

	function modelLabel(model: WorkOrderModel) {
		return model === 'fixed' ? m['commercial.fixed']() : m['commercial.hourly']();
	}

	function managerProfile(profile: WorkOrderOverview['managers'][number]['profile']) {
		if (profile === 'pm') return m['settings.management.pm']();
		if (profile === 'account') return m['settings.management.account']();
		return m['work_order_overview.project_lead']();
	}
</script>

<PageTitle parts={[m['work_orders.title'](), ...(overview ? [overview.order.code] : [])]} />

<div class="flex h-full min-h-0 min-w-0 flex-col">
	<header class="flex min-h-[49px] shrink-0 items-center gap-2 border-b px-3 sm:px-4">
		<SidebarToggle />
		<a href={list} class="min-w-0 truncate text-sm font-medium hover:underline">{m['work_orders.title']()}</a>
	</header>

	<div class="min-h-0 flex-1 overflow-y-auto">
		<div class="mx-auto max-w-5xl space-y-5 px-4 py-5 sm:px-6">
			{#if pending}
				<p role="status" class="text-sm text-muted-foreground">{m['common.loading']()}</p>
			{:else if error}
				<p role="alert" class="text-sm text-destructive">{error}</p>
				<Button variant="outline" size="sm" onclick={() => { refresh += 1; }}>{m['scopedIssues.retry']()}</Button>
			{:else if overview}
				{@const order = overview.order}
				<div class="space-y-2">
					<div class="flex flex-wrap items-center gap-2">
						<h1 class="text-xl font-semibold break-all">{order.code}</h1>
						<Badge variant="outline">{statusLabel(order.status)}</Badge>
					</div>
					<p class="text-sm whitespace-pre-wrap break-words">{order.description}</p>
				</div>

				<Tabs.Root bind:value={activeTab} class="min-w-0 gap-4">
					<Tabs.List class="h-auto w-fit max-w-full flex-wrap mobile-touch-targets" aria-label={m['work_orders.title']()}>
						<Tabs.Trigger value="overview">{m['work_order_overview.overview']()}</Tabs.Trigger>
						{#if overview.can_read_economics}
							<Tabs.Trigger value="economics">{m['work_order_economics.view']()}</Tabs.Trigger>
						{/if}
						<Tabs.Trigger value="activities">{m['work_order_activity.activities']()}</Tabs.Trigger>
						<Tabs.Trigger value="actuals">{m['work_order_activity.actuals']()}</Tabs.Trigger>
						{#if overview.offer || overview.attachments}
							<Tabs.Trigger value="documents">{m['work_order_overview.documents']()}</Tabs.Trigger>
						{/if}
						{#if overview.changes}
							<Tabs.Trigger value="changes">{m['work_order_overview.changes']()}</Tabs.Trigger>
						{/if}
					</Tabs.List>

					<Tabs.Content value="overview">
						{#if order.consumed_minutes != null}
							<div class="mb-4 space-y-3 rounded-lg border p-4">
								<BudgetMeter label={m['work_progress.order']()} consumed={order.consumed_minutes} budget={order.budget_minutes} status={order.budget_status} />
								{#if order.planned_minutes != null}
									<p class="text-sm">{m['work_progress.planned']()} · {formatBudgetHours(order.planned_minutes)}</p>
								{/if}
								{#if order.available_minutes != null}
									<p class="text-sm">{m['work_orders.available']()} · {formatBudgetHours(order.available_minutes)}</p>
								{/if}
								{#if order.forecast_overrun_minutes}
									<p role="status" class="text-sm font-medium text-amber-700 dark:text-amber-400">
										{m['work_progress.forecast_over']({ hours: formatBudgetHours(order.forecast_overrun_minutes) })}
									</p>
								{/if}
							</div>
						{/if}
						<dl class="grid grid-cols-1 gap-4 text-sm sm:grid-cols-2 lg:grid-cols-3">
							<div>
								<dt class="text-muted-foreground">{m['commercial.customer']()}</dt>
								<dd class="break-words">{order.client_name}</dd>
							</div>
							<div>
								<dt class="text-muted-foreground">{m['commercial.project']()}</dt>
								<dd><a class="break-words hover:underline" href="/{slug}/projects/{order.project_id}">{overview.project_name}</a></dd>
							</div>
							<div>
								<dt class="text-muted-foreground">{m['work_order_overview.managers']()}</dt>
								<dd>
									{#each overview.managers as manager}
										<div class="break-words">{manager.name} <span class="text-muted-foreground">· {managerProfile(manager.profile)}</span></div>
									{:else}
										{m['commercial.none']()}
									{/each}
								</dd>
							</div>
							<div>
								<dt class="text-muted-foreground">{m['work_orders.start_date']()}</dt>
								<dd>{order.starts_on ? dayFormat.format(new Date(order.starts_on)) : '—'}</dd>
							</div>
							<div>
								<dt class="text-muted-foreground">{m['work_order_overview.due_date']()}</dt>
								<dd>{order.due_on ? dayFormat.format(new Date(order.due_on)) : '—'}</dd>
							</div>
							{#if order.budget_minutes != null}
								<div>
									<dt class="text-muted-foreground">{m['commercial.budget']()}</dt>
									<dd>{order.budget_minutes.toLocaleString(getLocale())}</dd>
								</div>
							{/if}
							{#if order.amount_cents != null}
								<div>
									<dt class="text-muted-foreground">{modelLabel(order.model)}</dt>
									<dd>{currency.format(order.amount_cents / 100)}</dd>
								</div>
							{/if}
							{#if overview.offer}
								<div>
									<dt class="text-muted-foreground">{m['commercial.accepted_offer']()}</dt>
									<dd class="break-words">{overview.offer.code} · {dayFormat.format(new Date(overview.offer.accepted_on))}</dd>
								</div>
								{#if overview.offer.purchase_order}
									<div>
										<dt class="text-muted-foreground">{m['commercial.po']()}</dt>
										<dd class="break-words">{overview.offer.purchase_order}</dd>
									</div>
								{/if}
							{/if}
						</dl>
					</Tabs.Content>

					{#if overview.can_read_economics}
						<Tabs.Content value="economics">
							{#if activeTab === 'economics'}<WorkOrderEconomics {slug} {orderId} />{/if}
						</Tabs.Content>
					{/if}

					<Tabs.Content value="activities">
						{#if activeTab === 'activities'}<WorkOrderActivities {slug} {orderId} />{/if}
					</Tabs.Content>
					<Tabs.Content value="actuals">
						{#if activeTab === 'actuals'}<WorkOrderActuals {slug} {orderId} />{/if}
					</Tabs.Content>

					{#if overview.offer || overview.attachments}
						<Tabs.Content value="documents">
							<WorkOrderDocuments {slug} {overview} onAttached={addAttachment} />
						</Tabs.Content>
					{/if}

					{#if overview.changes}
						<Tabs.Content value="changes">
							<ol class="divide-y">
								{#each overview.changes as change}
									<li class="space-y-1 py-3 text-sm">
										<div class="flex flex-wrap items-center gap-x-2 gap-y-1">
											<span>{modelLabel(change.previous_model)}</span>
											<span>{currency.format(change.previous_amount_cents / 100)}</span>
											<span aria-hidden="true">→</span>
											<span>{modelLabel(change.model)}</span>
											<span>{currency.format(change.amount_cents / 100)}</span>
										</div>
										<div class="text-muted-foreground">
											{#if change.actor_name}{change.actor_name} · {/if}
											<time datetime={change.changed_at}>{timeFormat.format(new Date(change.changed_at))}</time>
										</div>
									</li>
								{:else}
									<li class="text-sm text-muted-foreground">{m['work_order_overview.no_changes']()}</li>
								{/each}
							</ol>
						</Tabs.Content>
					{/if}
				</Tabs.Root>
			{/if}
		</div>
	</div>
</div>
