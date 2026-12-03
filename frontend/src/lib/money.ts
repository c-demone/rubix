import { useSettings, type Currency } from "../state/settings"

/**
 * Fixed USD→CAD rate, only for the templates' rough estimates on the start
 * screen. Live estimates (POST /cost) come from Azure in the chosen currency
 * and are shown with formatAmount. Mid-market was roughly 1.36–1.41 through
 * late 2026.
 */
export const USD_TO_CAD = 1.38

/** Converts a USD amount into the chosen currency. */
export function convert(usd: number, to: Currency): number {
  return to === "CAD" ? usd * USD_TO_CAD : usd
}

const formatters: Partial<Record<Currency, Intl.NumberFormat>> = {}

/**
 * Formats a USD amount in the chosen currency, whole units. en-CA renders
 * CAD as "$1,242" and USD as "US$900", so the two can't be confused.
 */
export function formatMoney(usd: number, currency: Currency): string {
  const f = (formatters[currency] ??= new Intl.NumberFormat("en-CA", { style: "currency", currency, maximumFractionDigits: 0 }))
  return f.format(convert(usd, currency))
}

/** Hook form: re-renders when the currency setting changes. */
export function useMoney(): (usd: number) => string {
  const currency = useSettings((s) => s.currency)
  return (usd) => formatMoney(usd, currency)
}

/** Formats an amount that is already in its currency (no conversion). */
export function formatAmount(amount: number, currency: Currency, cents = false): string {
  return new Intl.NumberFormat("en-CA", { style: "currency", currency, maximumFractionDigits: cents ? 2 : 0, minimumFractionDigits: cents ? 2 : 0 }).format(amount)
}
