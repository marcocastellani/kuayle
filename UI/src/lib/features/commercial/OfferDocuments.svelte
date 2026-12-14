<script lang="ts">
	import { api } from '$lib/api/client';
	import { documentPath, uploadDocument, type DocumentKind } from '$lib/api/commercial';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { m } from '$lib/features/i18n/messages';

	let {
		slug,
		offerId,
		projectId = '',
		writable = false,
		kinds = ['offer', 'order']
	}: { slug: string; offerId: string; projectId?: string; writable?: boolean; kinds?: DocumentKind[] } = $props();

	let busy = $state(false);
	let message = $state('');
	let failed = $state(false);

	async function download(kind: DocumentKind) {
		busy = true;
		message = '';
		try {
			const { blob, filename } = await api.blob(documentPath(slug, offerId, kind, projectId));
			const url = URL.createObjectURL(blob);
			const link = document.createElement('a');
			link.href = url;
			link.download = filename ?? kind;
			link.click();
			setTimeout(() => URL.revokeObjectURL(url), 1000);
		} catch {
			failed = true;
			message = m['commercial.document_unavailable']();
		} finally {
			busy = false;
		}
	}

	async function upload(event: SubmitEvent, kind: DocumentKind) {
		event.preventDefault();
		const form = event.currentTarget as HTMLFormElement;
		const file = new FormData(form).get('file');
		if (!(file instanceof File) || !file.size) return;
		busy = true;
		message = '';
		try {
			await uploadDocument(slug, offerId, kind, file, projectId);
			form.reset();
			failed = false;
			message = m['commercial.document_saved']();
		} catch (error) {
			failed = true;
			message =
				(error as { error?: { code?: string } } | undefined)?.error?.code === 'OFFER_NOT_LINKED'
					? m['commercial.document_link_first']()
					: m['commercial.save_error']();
		} finally {
			busy = false;
		}
	}
</script>

<div class="space-y-2">
	{#if writable && !projectId && message !== m['commercial.document_link_first']()}
		<p class="text-sm text-muted-foreground">{m['commercial.document_link_first']()}</p>
	{/if}
	{#each kinds as kind}
		{@const title = kind === 'offer' ? m['commercial.offer_document']() : m['commercial.order_document']()}
		<div class="flex flex-wrap items-center gap-2">
			<Button type="button" variant="outline" disabled={busy} onclick={() => download(kind)}>{title}</Button>
			{#if writable}
				<form class="flex min-w-0 flex-wrap items-center gap-2" onsubmit={(e) => upload(e, kind)}>
					<Input
						class="max-w-56"
						type="file"
						name="file"
						aria-label={`${m['commercial.upload']()} · ${title}`}
						required
					/>
					<Button type="submit" variant="outline" disabled={busy}>{m['commercial.upload']()}</Button>
				</form>
			{/if}
		</div>
	{/each}
	{#if message}<p role={failed ? 'alert' : 'status'} class="text-sm">{message}</p>{/if}
</div>
