import { create } from "zustand"
import { persist } from "zustand/middleware"

export type IconSetId = "generic" | "azure"
export type Theme = "dark" | "light"
export type LlmProvider = "none" | "anthropic" | "openai-compatible" | "ollama"

/**
 * Per-user preferences. Never put secrets here: this is plain localStorage.
 * An LLM API key is sent to the backend and kept in the OS keychain.
 */
interface SettingsState {
  theme: Theme
  iconSet: IconSetId
  llm: { provider: LlmProvider; model: string; baseUrl: string }
  assistantOpen: boolean
  setTheme: (t: Theme) => void
  toggleTheme: () => void
  setIconSet: (id: IconSetId) => void
  setLlm: (v: Partial<SettingsState["llm"]>) => void
  toggleAssistant: (open?: boolean) => void
}

export const useSettings = create<SettingsState>()(
  persist(
    (set) => ({
      theme: "dark",
      iconSet: "generic",
      llm: { provider: "none", model: "", baseUrl: "" },
      assistantOpen: false,
      setTheme: (theme) => set({ theme }),
      toggleTheme: () => set((s) => ({ theme: s.theme === "dark" ? "light" : "dark" })),
      setIconSet: (iconSet) => set({ iconSet }),
      setLlm: (v) => set((s) => ({ llm: { ...s.llm, ...v } })),
      toggleAssistant: (open) => set((s) => ({ assistantOpen: open ?? !s.assistantOpen })),
    }),
    {
      name: "rubix.settings",
      version: 2,
      // v1 had no theme; keep everything else the user set.
      migrate: (old, from) => (from < 2 ? { theme: "dark", ...(old as object) } : old) as SettingsState,
    },
  ),
)
