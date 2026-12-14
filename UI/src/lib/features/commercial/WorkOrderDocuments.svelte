<script lang="ts">
	import { api } from '$lib/api/client';
	import {
		uploadWorkOrderDocument,
		workOrderDocumentPath,
		type WorkOrderAttachment,
		type WorkOrderOverview
	} from '$lib/api/work-order-overview';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { m } from '$lib/features/i18n/messages';
	import OfferDocuments from './OfferDocuments.svelte';

	let {
		slug, overview, onAttached
	}: { slug: string; overview: WorkOrderOverview; onAttached: (attachment: WorkOrderAttachment) => void } = $props();
	let pending = $state(false);
	let error = $state('');
	let message = $state('');
	const attachments = $derived(overview.attachments ?? []);

	async function download(attachment: WorkOrderAttachment) {
		pending = true;
		error = '';
		message = '';
		try {
			const { blob, filename } = await api.blob(workOrderDocumentPath(slug, overview.order.id, attachment.id));
			const url = URL.createObjectURL(blob);
			const link = document.createElement('a');
			link.href = url;
			link.download = filename ?? attachment.filename;
			link.click();
			setTimeout(() => URL.revokeObjectURL(url), 1000);
		} catch {
			error = m['commercial.document_unavailable']();
		} finally {
			pending = false;
		}
	}

	async function upload(event: SubmitEvent) {
		event.preventDefault();
		const form = event.currentTarget as HTMLFormElement;
		const file = new FormData(form).get('file');
		if (!(file instanceof File) || !file.size) return;
		pending = true;
		error = '';
		message = '';
		try {
			const attachment = await uploadWorkOrderDocument(slug, overview.order.id, file);
			onAttached(attachment);
			form.reset();
			message = m['commercial.document_saved']();
		} catch {
			error = m['commercial.save_error']();
		} finally {
			pending = false;
		}
	}
</script>

<div class="space-y-6">
	{#if overview.offer}
		<section class="space-y-2" aria-labelledby="shared-offer-documents">
			<h2 id="shared-offer-documents" class="text-sm font-semibold">{m['work_order_overview.shared_documents']()}</h2>
			{#if overview.shared_documents?.length}
				<OfferDocuments
					{slug}
					offerId={overview.offer.id}
					projectId={overview.order.project_id}
					kinds={overview.shared_documents}
				/>
			{:else}
				<p class="text-sm text-muted-foreground">{m['work_order_overview.no_documents']()}</p>
			{/if}
		</section>
	{/if}
	{#if overview.attachments}
		<section class="space-y-2" aria-labelledby="specific-work-order-attachments">
			<h2 id="specific-work-order-attachments" class="text-sm font-semibold">{m['work_order_overview.attachments']()}</h2>
			{#if attachments.length}
				<ul class="space-y-2">
					{#each attachments as attachment (attachment.id)}
						<li>
							<Button
								variant="outline"
								type="button"
								class="h-auto min-h-9 max-w-full whitespace-normal break-all"
								disabled={pending}
								onclick={() => download(attachment)}>{attachment.filename}</Button
							>
						</li>
					{/each}
				</ul>
			{:else}
				<p class="text-sm text-muted-foreground">{m['work_order_overview.no_documents']()}</p>
			{/if}
			{#if overview.can_attach}
				<form class="flex flex-wrap items-center gap-2 mobile-touch-targets" onsubmit={upload}>
					<Input
						type="file"
						name="file"
						class="w-auto max-w-full"
						aria-label={m['work_order_overview.attachments']()}
						required
						disabled={pending}
					/>
					<Button type="submit" variant="outline" disabled={pending}>{m['commercial.upload']()}</Button>
				</form>
			{/if}
		</section>
	{/if}

	{#if error}
		<p role="alert" class="text-sm text-destructive">{error}</p>
	{:else if message}
		<p role="status" class="text-sm">{message}</p>
	{/if}
</div>
