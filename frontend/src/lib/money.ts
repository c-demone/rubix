import { useSettings, type Currency } from "../state/settings"

/**
 * Fixed USD→CAD rate for estimates until the cost backend lands. Azure's
 * retail prices API and Cost Management both return CAD directly, so this
 * goes away then. Mid-market was roughly 1.36–1.41 through late 2026.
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
