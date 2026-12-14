<script lang="ts">
	import { page } from '$app/state';
	import CommercialSettings from '$lib/features/commercial/CommercialSettings.svelte';

	const slug = $derived(page.params.workspaceSlug ?? '');
</script>

{#key slug}
	<CommercialSettings {slug} />
{/key}
