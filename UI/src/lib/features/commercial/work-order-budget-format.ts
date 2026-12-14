import { getLocale, m } from '$lib/features/i18n/messages';

export function formatBudgetHours(minutes: number | null) {
	if (minutes === null) return m['work_order_budget.unset']();
	return new Intl.NumberFormat(getLocale(), {
		style: 'unit',
		unit: 'hour',
		unitDisplay: 'short',
		maximumFractionDigits: 2
	}).format(minutes / 60);
}

export function budgetInputMinutes(hours: number | undefined) {
	return hours === undefined ? null : Math.round(hours * 60);
}
