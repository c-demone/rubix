import { useEffect } from "react"
import { create } from "zustand"
import { getBackend, getOptions, type OptionsList } from "../lib/api"
import { useDiagramConnection } from "./connections"
import { useDiagram } from "./diagram"
import { useSettings } from "./settings"

type Slot = OptionsList | "loading" | "error"

interface OptionsState {
  /** Pick lists by field|region|connection|subscription|currency. rubixd caches Azure's answers; this avoids asking it twice. */
  lists: Record<string, Slot>
  load: (field: string, region: string, connection: string, subscription: string, currency: string) => void
}

export const optionsKey = (field: string, region: string, connection: string, subscription: string, currency: string) =>
  [field, region, connection, subscription, currency].join("|")

export const useOptions = create<OptionsState>()((set, get) => ({
  lists: {},
  load: (field, region, connection, subscription, currency) => {
    const key = optionsKey(field, region, connection, subscription, currency)
    if (get().lists[key]) return
    set((s) => ({ lists: { ...s.lists, [key]: "loading" } }))
    void (async () => {
      try {
        const l = await getOptions(await getBackend(), field, { region, connection, subscription, currency })
        set((s) => ({ lists: { ...s.lists, [key]: l } }))
      } catch {
        set((s) => ({ lists: { ...s.lists, [key]: "error" } }))
      }
    })()
  },
}))

/**
 * The live list for a field in a region, for the diagram's subscription
 * (through its connection) and currency. Loads on first use; undefined until it arrives or when rubixd
 * can't be reached (the field then keeps its built-in choices).
 */
export function useLiveOptions(field: string | undefined, region: string): OptionsList | undefined {
  const connection = useDiagramConnection()?.id ?? ""
  const subscription = useDiagram((s) => s.diagram?.metadata.target?.scope) ?? ""
  const currency = useSettings((s) => s.currency)
  const r = field === "region" ? "" : region
  const slot = useOptions((s) => (field ? s.lists[optionsKey(field, r, connection, subscription, currency)] : undefined))
  const load = useOptions((s) => s.load)
  useEffect(() => {
    if (field) load(field, r, connection, subscription, currency)
  }, [field, r, connection, subscription, currency, load])
  return typeof slot === "object" ? slot : undefined
}
