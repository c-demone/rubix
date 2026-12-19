import { create } from "zustand"
import { getBackend, getIconPack, type IconPack } from "../lib/api"

/**
 * The Azure icon pack rubixd keeps, as object URLs per icon kind. The SVGs
 * are shown in <img> tags, where an SVG can't run scripts.
 */
interface IconsState {
  pack: IconPack | null
  urls: Record<string, string>
  /** The same icons as SVG text, for exports. */
  svgs: Record<string, string>
  termsUrl: string
  loaded: boolean
  load: () => Promise<void>
}

export const useIcons = create<IconsState>((set, get) => ({
  pack: null,
  urls: {},
  svgs: {},
  termsUrl: "https://learn.microsoft.com/en-us/azure/architecture/icons/",
  loaded: false,
  load: async () => {
    try {
      const st = await getIconPack(await getBackend())
      for (const u of Object.values(get().urls)) URL.revokeObjectURL(u)
      const urls: Record<string, string> = {}
      for (const [kind, svg] of Object.entries(st.icons)) urls[kind] = URL.createObjectURL(new Blob([svg], { type: "image/svg+xml" }))
      set({ pack: st.installed, urls, svgs: { ...st.icons }, termsUrl: st.terms_url || get().termsUrl, loaded: true })
    } catch {
      set({ loaded: true })
    }
  },
}))
