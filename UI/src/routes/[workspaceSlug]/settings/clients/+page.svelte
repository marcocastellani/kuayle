<script lang="ts">
	import { page } from '$app/state';
	import ClientsSettings from '$lib/features/commercial/ClientsSettings.svelte';

	const slug = $derived(page.params.workspaceSlug ?? '');
</script>

{#key slug}
	<ClientsSettings {slug} />
{/key}
