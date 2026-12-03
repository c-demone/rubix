import { useEffect } from "react"
import { create } from "zustand"
import { getBackend, getOptions, type OptionsList } from "../lib/api"
import { useSelectedConnection } from "./connections"
import { useSettings } from "./settings"

type Slot = OptionsList | "loading" | "error"

interface OptionsState {
  /** Pick lists by field|region|connection|currency. rubixd caches Azure's answers; this avoids asking it twice. */
  lists: Record<string, Slot>
  load: (field: string, region: string, connection: string, currency: string) => void
}

export const optionsKey = (field: string, region: string, connection: string, currency: string) =>
  [field, region, connection, currency].join("|")

export const useOptions = create<OptionsState>()((set, get) => ({
  lists: {},
  load: (field, region, connection, currency) => {
    const key = optionsKey(field, region, connection, currency)
    if (get().lists[key]) return
    set((s) => ({ lists: { ...s.lists, [key]: "loading" } }))
    void (async () => {
      try {
        const l = await getOptions(await getBackend(), field, { region, connection, currency })
        set((s) => ({ lists: { ...s.lists, [key]: l } }))
      } catch {
        set((s) => ({ lists: { ...s.lists, [key]: "error" } }))
      }
    })()
  },
}))

/**
 * The live list for a field in a region, for the selected connection and
 * currency. Loads on first use; undefined until it arrives or when rubixd
 * can't be reached (the field then keeps its built-in choices).
 */
export function useLiveOptions(field: string | undefined, region: string): OptionsList | undefined {
  const connection = useSelectedConnection()?.id ?? ""
  const currency = useSettings((s) => s.currency)
  const r = field === "region" ? "" : region
  const slot = useOptions((s) => (field ? s.lists[optionsKey(field, r, connection, currency)] : undefined))
  const load = useOptions((s) => s.load)
  useEffect(() => {
    if (field) load(field, r, connection, currency)
  }, [field, r, connection, currency, load])
  return typeof slot === "object" ? slot : undefined
}
