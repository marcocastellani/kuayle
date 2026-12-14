<script lang="ts">
	import { activeWorkOrderOptions, assignCardWorkOrder, getCardWorkOrder, type CardWorkOrder } from '$lib/api/card-work-order';
	import SelectField from '$lib/components/shared/SelectField.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import { m } from '$lib/features/i18n/messages';
	import { workOrderStatusLabel } from '$lib/features/commercial/work-order-status';

	let { slug, issueId, projectId, onChanged }: { slug: string; issueId: string; projectId: string | null; onChanged: () => void } = $props();
	let association = $state<CardWorkOrder>();
	let options = $state<{value: string; label: string}[]>([]);
	let destination = $state('');
	let pending = $state(false);
	let error = $state('');

	$effect(() => {
		const workspace = slug;
		const card = issueId;
		const project = projectId;
		let current = true;
		association = undefined;
		options = [];
		destination = '';
		error = '';
		void getCardWorkOrder(workspace, card).then(async (result) => {
			if (!current) return;
			association = result;
			if (project && result.can_assign) {
				const choices = await activeWorkOrderOptions(workspace, project);
				if (current) options = choices;
			}
		}).catch((reason) => {
			if (current && ![403, 404].includes(reason?.status)) error = m['commercial.load_error']();
		});
		return () => { current = false; };
	});

	async function assign(event: SubmitEvent) {
		event.preventDefault();
		if (!projectId || !destination || pending) return;
		pending = true;
		error = '';
		try {
			association = await assignCardWorkOrder(slug, issueId, destination);
			onChanged();
		} catch {
			error = m['commercial.save_error']();
		} finally {
			pending = false;
		}
	}
</script>

{#if association || error}
	<section class="space-y-2 text-sm" aria-label={m['card_work_order.label']()}>
		<h3 class="font-medium">{m['card_work_order.label']()}</h3>
		{#if error}<p role="alert" class="text-destructive">{error}</p>{/if}
		{#if association?.work_order}
			<div class="flex flex-wrap items-center gap-2">
				<a class="underline underline-offset-2" href="/{slug}/projects/work-orders/{association.work_order.id}">{association.work_order.code}</a>
				<Badge variant="outline">{workOrderStatusLabel(association.work_order.status)}</Badge>
			</div>
		{:else if association}
			<p class="text-muted-foreground">{m['card_work_order.none']()}</p>
			{#if association.can_assign && options.length}
				<form class="flex flex-wrap items-center gap-2" onsubmit={assign}>
					<SelectField aria-label={m['card_work_order.label']()} {options} bind:value={destination} placeholder={m['card_work_order.choose']()} disabled={pending} />
					<Button type="submit" size="sm" disabled={!destination || pending}>{m['card_work_order.assign']()}</Button>
				</form>
			{/if}
		{/if}
	</section>
{/if}
