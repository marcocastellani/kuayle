<script lang="ts">
	import CardWorkOrder from './CardWorkOrder.svelte';
	import IssueTimeEntries from './IssueTimeEntries.svelte';
	import IssueWorkProgress from './IssueWorkProgress.svelte';

	let { slug, issueId, projectId, canLog }: {
		slug: string;
		issueId: string;
		projectId: string | null;
		canLog: boolean;
	} = $props();

	let revision = $state(0);
</script>

<div class="space-y-3">
	{#if projectId}
		<CardWorkOrder {slug} {issueId} {projectId} onChanged={() => { revision += 1; }} />
		<IssueWorkProgress {slug} {issueId} {revision} />
	{/if}
	{#if canLog}
		<IssueTimeEntries {slug} {issueId} onRecorded={() => { revision += 1; }} />
	{/if}
</div>
