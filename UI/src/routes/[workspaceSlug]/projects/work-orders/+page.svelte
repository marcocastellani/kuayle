<script lang="ts">
	import { page } from '$app/state';
	import WorkOrders from '$lib/features/commercial/WorkOrders.svelte';

	const slug = $derived(page.params.workspaceSlug ?? '');
	const projectId = $derived(page.url.searchParams.get('project') ?? '');
</script>

{#key slug + ':' + projectId}
	<WorkOrders {slug} {projectId} />
{/key}
