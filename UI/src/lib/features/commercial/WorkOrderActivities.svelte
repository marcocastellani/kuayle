<script lang="ts">
	import { listWorkOrderActivities, type WorkOrderActivity } from '$lib/api/work-order-activity';
	import { Badge } from '$lib/components/ui/badge';
	import { m } from '$lib/features/i18n/messages';

	let { slug, orderId }: { slug: string; orderId: string } = $props();

	let activities = $state<WorkOrderActivity[]>([]);
	let loading = $state(true);
	let failed = $state(false);

	$effect(() => {
		let current = true;
		loading = true;
		failed = false;
		listWorkOrderActivities(slug, orderId)
			.then((items) => { if (current) activities = items; })
			.catch(() => { if (current) failed = true; })
			.finally(() => { if (current) loading = false; });
		return () => { current = false; };
	});
</script>

{#if loading}
	<p role="status" class="text-sm text-muted-foreground">{m['common.loading']()}</p>
{:else if failed}
	<p role="alert" class="text-sm text-destructive">{m['commercial.load_error']()}</p>
{:else}
	<ul class="divide-y">
		{#each activities as activity (activity.id)}
			<li class="flex flex-wrap items-start justify-between gap-2 py-3">
				<a class="min-w-0 break-words hover:underline" href="/{slug}/issue/{activity.identifier}">
					<span class="mr-2 text-muted-foreground">{activity.identifier}</span>{activity.title}
				</a>
				<Badge variant="outline">{activity.status}</Badge>
			</li>
		{:else}
			<li class="text-sm text-muted-foreground">{m['work_order_activity.no_activities']()}</li>
		{/each}
	</ul>
{/if}
