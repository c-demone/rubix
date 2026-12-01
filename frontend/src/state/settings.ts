import { create } from "zustand"
import { persist } from "zustand/middleware"

export type IconSetId = "generic" | "azure"
export type Theme = "dark" | "light"
export type LlmProvider = "none" | "anthropic" | "openai-compatible" | "ollama"
export type Currency = "CAD" | "USD"

/**
 * Per-user preferences. Never put secrets here: this is plain localStorage.
 * An LLM API key is sent to the backend and kept in the OS keychain.
 */
interface SettingsState {
  theme: Theme
  iconSet: IconSetId
  llm: { provider: LlmProvider; model: string; baseUrl: string }
  assistantOpen: boolean
  /** Every cost in the app is shown in this currency. */
  currency: Currency
  /**
   * @deprecated SSH keys are per connection now (state/connections.ts). Kept
   * only so an existing key seeds connections that have none; remove in v1.0.
   */
  sshPublicKey: string
  setTheme: (t: Theme) => void
  toggleTheme: () => void
  setIconSet: (id: IconSetId) => void
  setLlm: (v: Partial<SettingsState["llm"]>) => void
  toggleAssistant: (open?: boolean) => void
  setCurrency: (c: Currency) => void
  setSshPublicKey: (k: string) => void
}

export const useSettings = create<SettingsState>()(
  persist(
    (set) => ({
      theme: "dark",
      iconSet: "generic",
      llm: { provider: "none", model: "", baseUrl: "" },
      assistantOpen: false,
      currency: "CAD",
      sshPublicKey: "",
      setTheme: (theme) => set({ theme }),
      toggleTheme: () => set((s) => ({ theme: s.theme === "dark" ? "light" : "dark" })),
      setIconSet: (iconSet) => set({ iconSet }),
      setLlm: (v) => set((s) => ({ llm: { ...s.llm, ...v } })),
      toggleAssistant: (open) => set((s) => ({ assistantOpen: open ?? !s.assistantOpen })),
      setCurrency: (currency) => set({ currency }),
      setSshPublicKey: (sshPublicKey) => set({ sshPublicKey: sshPublicKey.trim() }),
    }),
    {
      name: "rubix.settings",
      version: 3,
      // v1 had no theme, v2 no currency or SSH key; keep everything else the user set.
      migrate: (old, from) => ({
        ...(from < 2 ? { theme: "dark" } : {}),
        ...(from < 3 ? { currency: "CAD", sshPublicKey: "" } : {}),
        ...(old as object),
      }) as SettingsState,
    },
  ),
)
