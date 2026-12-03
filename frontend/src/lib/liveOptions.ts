import type { OptionsList } from "./api"

/** A problem with the current value: not offered here, or not available to the subscription. */
export function liveProblem(list: OptionsList | undefined, value: string): string {
  if (!list || !value) return ""
  const o = list.options.find((x) => x.value.toLowerCase() === value.toLowerCase())
  if (o?.disabled) return `${value}: ${o.reason ?? "not available"}`
  if (!o && list.source !== "built-in") return `${value} isn't ${list.source === "azure" ? "offered to your subscription" : "sold"} in ${list.region ?? "this region"}`
  return ""
}
