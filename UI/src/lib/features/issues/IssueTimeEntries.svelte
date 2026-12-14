<script lang="ts">
	import { listCardTime, recordCardTime, type CardTimeEntry } from '$lib/api/card-time';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { Textarea } from '$lib/components/ui/textarea';
	import { formatBudgetHours } from '$lib/features/commercial/work-order-budget-format';
	import { getLocale, m } from '$lib/features/i18n/messages';

	let { slug, issueId, onRecorded }: { slug: string; issueId: string; onRecorded: () => void } = $props();

	let open = $state(false);
	let loading = $state(false);
	let pending = $state(false);
	let entries = $state<CardTimeEntry[]>([]);
	let hours = $state<number | undefined>();
	let workedOn = $state('');
	let note = $state('');
	let error = $state('');
	let budgetExceeded = $state(false);
	let retry: { payload: string; requestId: string } | undefined;
	const id = $props.id();

	function today() {
		const now = new Date();
		return [
			now.getFullYear(),
			String(now.getMonth() + 1).padStart(2, '0'),
			String(now.getDate()).padStart(2, '0')
		].join('-');
	}

	function onOpenChange(next: boolean) {
		open = next;
		if (!next || loading || pending) return;
		workedOn ||= today();
		void load();
	}

	async function load() {
		error = '';
		budgetExceeded = false;
		loading = true;
		entries = [];
		try {
			entries = await listCardTime(slug, issueId);
		} catch {
			error = m['card_time.load_error']();
		} finally {
			loading = false;
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		const minutes = Math.round((hours ?? 0) * 60);
		if (pending || minutes < 1 || minutes > 1440 || !workedOn) return;
		const fields = { worked_on: workedOn, minutes, note: note.trim() };
		const payload = JSON.stringify(fields);
		if (retry?.payload !== payload) retry = { payload, requestId: crypto.randomUUID() };
		pending = true;
		error = '';
		try {
			const result = await recordCardTime(slug, issueId, { ...fields, request_id: retry.requestId });
			entries = [result, ...entries.filter((entry) => entry.id !== result.id)]
				.sort((a, b) => b.worked_on.localeCompare(a.worked_on));
			hours = undefined;
			note = '';
			retry = undefined;
			budgetExceeded = result.budget_exceeded === true;
			onRecorded();
		} catch (reason) {
			const code = (reason as { error?: { code?: string } } | undefined)?.error?.code;
			error = code === 'WORK_ORDER_INACTIVE' ? m['card_time.no_active_order']() : m['card_time.save_error']();
		} finally {
			pending = false;
		}
	}
</script>

<Dialog.Root {open} {onOpenChange}>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button {...props} type="button" size="sm" variant="outline">{m['card_time.title']()}</Button>
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Content class="max-h-[85dvh] overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title>{m['card_time.title']()}</Dialog.Title>
		</Dialog.Header>
		{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
		{#if budgetExceeded}<p role="status" class="text-sm font-medium text-destructive">{m['work_progress.recorded_over']()}</p>{/if}
		<form class="mobile-touch-targets grid gap-3" onsubmit={save}>
			<div class="grid gap-3 sm:grid-cols-2">
				<div class="space-y-1">
					<Label for={id + '-date'}>{m['card_time.worked_on']()}</Label>
					<Input id={id + '-date'} type="date" bind:value={workedOn} required disabled={pending} />
				</div>
				<div class="space-y-1">
					<Label for={id + '-hours'}>{m['card_time.hours']()}</Label>
					<Input id={id + '-hours'} type="number" bind:value={hours} min="0.016" max="24" step="any" required disabled={pending} />
				</div>
			</div>
			<div class="space-y-1">
				<Label for={id + '-note'}>{m['card_time.note']()}</Label>
				<Textarea id={id + '-note'} bind:value={note} maxlength={4000} disabled={pending} />
			</div>
			<Button type="submit" class="justify-self-start" disabled={pending || loading || !hours}>{m['card_time.log']()}</Button>
		</form>

		<section aria-label={m['card_time.mine']()}>
			<h3 class="font-medium">{m['card_time.mine']()}</h3>
			{#if loading}
				<p role="status" class="text-sm text-muted-foreground">{m['common.loading']()}</p>
			{:else if entries.length > 0}
				<ul class="divide-y text-sm">
					{#each entries as entry (entry.id)}
						<li class="py-2">
							<time datetime={entry.worked_on}>{new Date(entry.worked_on + 'T00:00:00').toLocaleDateString(getLocale())}</time>
							<span class="ps-2 font-semibold">{formatBudgetHours(entry.minutes)}</span>
							{#if entry.note}<p class="whitespace-pre-wrap break-words">{entry.note}</p>{/if}
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	</Dialog.Content>
</Dialog.Root>
