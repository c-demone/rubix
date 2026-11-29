import { create } from "zustand"
import { persist } from "zustand/middleware"

export type IconSetId = "generic" | "azure"
export type LlmProvider = "none" | "anthropic" | "openai-compatible" | "ollama"

/**
 * Per-user preferences. Never put secrets here: this is plain localStorage.
 * An LLM API key is sent to the backend and kept in the OS keychain.
 */
interface SettingsState {
  iconSet: IconSetId
  llm: { provider: LlmProvider; model: string; baseUrl: string }
  assistantOpen: boolean
  setIconSet: (id: IconSetId) => void
  setLlm: (v: Partial<SettingsState["llm"]>) => void
  toggleAssistant: (open?: boolean) => void
}

export const useSettings = create<SettingsState>()(
  persist(
    (set) => ({
      iconSet: "generic",
      llm: { provider: "none", model: "", baseUrl: "" },
      assistantOpen: false,
      setIconSet: (iconSet) => set({ iconSet }),
      setLlm: (v) => set((s) => ({ llm: { ...s.llm, ...v } })),
      toggleAssistant: (open) => set((s) => ({ assistantOpen: open ?? !s.assistantOpen })),
    }),
    { name: "rubix.settings", version: 1 },
  ),
)
