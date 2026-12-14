<script lang="ts">
	import { page } from '$app/state';
	import WorkOrderDetail from '$lib/features/commercial/WorkOrderDetail.svelte';

	const slug = $derived(page.params.workspaceSlug ?? '');
	const orderId = $derived(page.params.workOrderId ?? '');
</script>

{#key slug + ':' + orderId}
	<WorkOrderDetail {slug} {orderId} listQuery={page.url.search} />
{/key}
