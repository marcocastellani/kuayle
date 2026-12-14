<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import type { WorkOrderListQuery, WorkOrderStatus, WorkOrderModel, WorkOrderSort } from '$lib/api/work-orders';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import * as Collapsible from '$lib/components/ui/collapsible';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { m } from '$lib/features/i18n/messages';
	import { workOrderBillingLabels } from './work-order-list';
	import { workOrderStatusLabel } from './work-order-status';

	let { query, groupBy, canReadAmount, billingStatuses, onQuery, onGroup }: {
		query: WorkOrderListQuery;
		groupBy: 'none' | 'client';
		canReadAmount: boolean;
		billingStatuses: string[];
		onQuery: (fields: WorkOrderListQuery) => void;
		onGroup: (group: 'none' | 'client') => void;
	} = $props();

	let open = $state(false);
	const statusOptions: { value: 'all' | WorkOrderStatus; label: string }[] = [
		{ value: 'all', label: m['work_orders.all_statuses']() },
		...(['draft', 'active', 'suspended', 'closed'] as const).map((value) => ({ value, label: workOrderStatusLabel(value) }))
	];
	const billingOptions = $derived([
		{ value: 'all', label: m['work_orders.all_statuses']() },
		...billingStatuses.map((value) => ({ value, label: workOrderBillingLabels(value) }))
	]);
	const sortOptions = $derived<{ value: WorkOrderSort; label: string }[]>([
		{ value: 'code', label: m['work_orders.code']() },
		{ value: 'due_on', label: m['issue.due_date']() },
		{ value: 'available', label: m['work_orders.sort_available']() },
		...(canReadAmount ? [{ value: 'amount_desc' as const, label: m['work_orders.sort_amount']() }] : [])
	]);
</script>

<Collapsible.Root bind:open class="space-y-3 border-b py-3 mobile-touch-targets">
	<div class="grid gap-3 sm:grid-cols-2">
		<div class="grid gap-1.5">
			<Label for="work-orders-search-client">{m['work_orders.search_client']()}</Label>
			<Input
				id="work-orders-search-client"
				type="search"
				maxlength={100}
				value={query.client ?? ''}
				oninput={(event) => onQuery({ client: event.currentTarget.value })}
			/>
		</div>
		<div class="grid gap-1.5">
			<Label for="work-orders-search-order">{m['work_orders.search_order']()}</Label>
			<Input
				id="work-orders-search-order"
				type="search"
				maxlength={100}
				value={query.q ?? ''}
				oninput={(event) => onQuery({ q: event.currentTarget.value })}
			/>
		</div>
	</div>
	<Collapsible.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="outline" size="sm">
				{m['work_orders.filters']()}
				<ChevronDown aria-hidden="true" class={open ? 'rotate-180' : ''} />
			</Button>
		{/snippet}
	</Collapsible.Trigger>
	<Collapsible.Content class="grid gap-x-4 gap-y-3 sm:grid-cols-2 lg:grid-cols-3">
		<div class="grid gap-1.5">
			<Label for="work-orders-status">{m['work_orders.status']()}</Label>
			<SelectField
				id="work-orders-status"
				bind:value={() => query.status || 'all', (value) => onQuery({ status: value === 'all' ? undefined : value })}
				options={statusOptions}
			/>
		</div>
		<div class="grid gap-1.5">
			<Label for="work-orders-model">{m['commercial.model']()}</Label>
			<SelectField
				id="work-orders-model"
				bind:value={() => query.model || 'all', (value) => onQuery({ model: value === 'all' ? undefined : value })}
				options={[
					{ value: 'all', label: m['work_orders.all_types']() },
					{ value: 'fixed', label: m['commercial.fixed']() },
					{ value: 'hourly', label: m['commercial.hourly']() },
					{ value: 'internal', label: m['work_orders.internal']() }
				] satisfies { value: 'all' | WorkOrderModel | 'internal'; label: string }[]}
			/>
		</div>
		{#if billingStatuses.length}
			<div class="grid gap-1.5">
				<Label for="work-orders-billing">{m['work_orders.billing']()}</Label>
				<SelectField
					id="work-orders-billing"
					bind:value={() => query.billing_status || 'all', (value) => onQuery({ billing_status: value === 'all' ? undefined : value })}
					options={billingOptions}
				/>
			</div>
		{/if}
		<div class="grid gap-1.5">
			<Label for="work-orders-from">{m['work_orders.period_from']()}</Label>
			<Input
				id="work-orders-from"
				type="date"
				value={query.from ?? ''}
				onchange={(event) => onQuery({ from: event.currentTarget.value })}
			/>
		</div>
		<div class="grid gap-1.5">
			<Label for="work-orders-to">{m['work_orders.period_to']()}</Label>
			<Input
				id="work-orders-to"
				type="date"
				value={query.to ?? ''}
				onchange={(event) => onQuery({ to: event.currentTarget.value })}
			/>
		</div>
		<div class="grid gap-1.5">
			<Label for="work-orders-sort">{m['work_orders.sort']()}</Label>
			<SelectField
				id="work-orders-sort"
				bind:value={() => query.sort ?? 'code', (value) => onQuery({ sort: value })}
				options={sortOptions}
			/>
		</div>
		<div class="grid gap-1.5">
			<Label for="work-orders-group">{m['work_orders.group_by']()}</Label>
			<SelectField
				id="work-orders-group"
				bind:value={() => groupBy, (value) => onGroup(value === 'client' ? 'client' : 'none')}
				options={[
					{ value: 'none', label: m['commercial.none']() },
					{ value: 'client', label: m['commercial.customer']() }
				]}
			/>
		</div>
		<div class="flex items-center gap-2">
			<Checkbox
				id="work-orders-hide-closed"
				checked={query.hide_closed ?? false}
				onCheckedChange={(checked) => onQuery({ hide_closed: checked })}
			/>
			<Label for="work-orders-hide-closed">{m['work_orders.hide_closed']()}</Label>
		</div>
	</Collapsible.Content>
</Collapsible.Root>
