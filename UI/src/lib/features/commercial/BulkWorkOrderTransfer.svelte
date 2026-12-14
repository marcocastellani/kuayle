<script lang="ts">
	import { commercialAccess } from '$lib/api/commercial';
	import type { WorkOrderTransferPlan } from '$lib/api/card-work-order';
	import { Button } from '$lib/components/ui/button';
	import { m } from '$lib/features/i18n/messages';
	import { BriefcaseBusiness } from '@lucide/svelte';
	import WorkOrderTransferDialog from './WorkOrderTransferDialog.svelte';

	/** Offers the work order change when every selected card is in one project the user can assign. */
	let { slug, issues, class: className = '', onTransferred }: {
		slug: string;
		issues: { id: string; project_id?: string | null }[];
		class?: string;
		onTransferred: (plan: WorkOrderTransferPlan) => void;
	} = $props();

	let open = $state(false);
	let allowed = $state(false);
	const projectId = $derived.by(() => {
		const projects = new Set(issues.map((issue) => issue.project_id ?? ''));
		const [only] = projects;
		return projects.size === 1 && only ? only : '';
	});
	// Keep the selection the dialog was opened for, even if the list refreshes.
	let cardIds = $state<string[]>([]);

	$effect(() => {
		const workspace = slug;
		const project = projectId;
		allowed = false;
		if (!project) return;
		let live = true;
		void commercialAccess(workspace, project)
			.then((access) => { if (live) allowed = !!access?.work_assign; })
			.catch(() => {});
		return () => { live = false; };
	});
</script>

{#if allowed && projectId}
	<Button variant="plain" class={className} onclick={() => { cardIds = issues.map((issue) => issue.id); open = true; }}>
		<BriefcaseBusiness size={12} />
		{m['work_order_transfer.open']()}
	</Button>
	<WorkOrderTransferDialog bind:open {slug} {projectId} {cardIds} {onTransferred} />
{/if}
