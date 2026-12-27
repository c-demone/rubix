import { create } from "zustand"
import { persist } from "zustand/middleware"
import type { LineLabels } from "../lib/lines"
import { useRightPanel } from "./rightPanel"

export type IconSetId = "generic" | "azure"
export type Theme = "dark" | "light"
export type LlmProvider = "none" | "anthropic" | "openai" | "gemini" | "copilot" | "local"
export type Currency = "CAD" | "USD"
/** What connection lines are labelled with: ports (default), relationship names, or nothing. */
export type { LineLabels }
/** Which role-grant lines the canvas draws on top: none (default), the selected box's, or all. */
export type GrantLines = "selected" | "all" | "off"

/**
 * Per-user preferences. Never put secrets here: this is plain localStorage.
 * An LLM API key is sent to the backend and kept in the OS keychain.
 */
interface SettingsState {
  theme: Theme
  iconSet: IconSetId
  /** Boxes tinted by category, with a legend on the canvas (Settings › Appearance). */
  categoryColours: boolean
  llm: { provider: LlmProvider; model: string; baseUrl: string }
  assistantOpen: boolean
  /** Every cost in the app is shown in this currency. */
  currency: Currency
  grantLines: GrantLines
  lineLabels: LineLabels
  /** How many deployed versions of each diagram rubixd keeps for rollback. */
  keepVersions: number
  /** Days a chat with the assistant is kept after its last message; 0 saves none. */
  keepChatDays: number
  /** Settings › State: production Deploys need shared state (off: Review warns only). */
  prodSharedState: boolean
  /**
   * @deprecated SSH keys are per connection now (state/connections.ts). Kept
   * only so an existing key seeds connections that have none; remove in v1.0.
   */
  sshPublicKey: string
  setTheme: (t: Theme) => void
  toggleTheme: () => void
  setIconSet: (id: IconSetId) => void
  setCategoryColours: (on: boolean) => void
  setLlm: (v: Partial<SettingsState["llm"]>) => void
  toggleAssistant: (open?: boolean) => void
  setCurrency: (c: Currency) => void
  setGrantLines: (g: GrantLines) => void
  setLineLabels: (l: LineLabels) => void
  setKeepVersions: (n: number) => void
  setKeepChatDays: (n: number) => void
  setProdSharedState: (on: boolean) => void
  setSshPublicKey: (k: string) => void
  /** Check for a new Rubix on start and every few hours (desktop app). */
  autoUpdate: boolean
  setAutoUpdate: (on: boolean) => void
}

export const useSettings = create<SettingsState>()(
  persist(
    (set) => ({
      theme: "dark",
      iconSet: "generic",
      categoryColours: true,
      llm: { provider: "none", model: "", baseUrl: "" },
      assistantOpen: false,
      currency: "CAD",
      grantLines: "off",
      lineLabels: "ports",
      keepVersions: 10,
      keepChatDays: 30,
      prodSharedState: false,
      sshPublicKey: "",
      autoUpdate: true,
      setAutoUpdate: (autoUpdate) => set({ autoUpdate }),
      setTheme: (theme) => set({ theme }),
      toggleTheme: () => set((s) => ({ theme: s.theme === "dark" ? "light" : "dark" })),
      setIconSet: (iconSet) => set({ iconSet }),
      setCategoryColours: (categoryColours) => set({ categoryColours }),
      setLlm: (v) => set((s) => ({ llm: { ...s.llm, ...v } })),
      toggleAssistant: (open) => set((s) => {
        const next = open ?? !s.assistantOpen
        if (next) useRightPanel.getState().bring("assistant")
        return { assistantOpen: next }
      }),
      setCurrency: (currency) => set({ currency }),
      setGrantLines: (grantLines) => set({ grantLines }),
      setLineLabels: (lineLabels) => set({ lineLabels }),
      setKeepVersions: (n) => set({ keepVersions: Math.min(100, Math.max(1, Math.round(n) || 10)) }),
      setKeepChatDays: (n) => set({ keepChatDays: Math.min(3650, Math.max(0, Math.round(n) || 0)) }),
      setProdSharedState: (prodSharedState) => set({ prodSharedState }),
      setSshPublicKey: (sshPublicKey) => set({ sshPublicKey: sshPublicKey.trim() }),
    }),
    {
      name: "rubix.settings",
      version: 8,
      // v1 had no theme, v2 no currency or SSH key, v3 no grant lines; keep everything else the user set.
      migrate: (old, from) => ({
        ...(from < 2 ? { theme: "dark" } : {}),
        ...(from < 3 ? { currency: "CAD", sshPublicKey: "" } : {}),
        ...(from < 5 ? { grantLines: "off" } : {}),
        ...(from < 6 ? { lineLabels: "ports" } : {}),
        ...(old as object),
        // v7: the assistant's providers came with its backend; the old
        // OpenAI-compatible and Ollama choices are both a local model now.
        // v8: the access view is one of the canvas's views now (state/diagram.ts).
        ...(from < 8 && (old as { grantLines?: string }).grantLines === "access" ? { grantLines: "off" } : {}),
        ...(from < 7 ? { llm: migrateLlm((old as Partial<SettingsState>).llm) } : {}),
      }) as SettingsState,
    },
  ),
)

function migrateLlm(llm?: { provider?: string; model?: string; baseUrl?: string }): SettingsState["llm"] {
  const p = llm?.provider
  const provider: LlmProvider = p === "anthropic" ? "anthropic" : p === "ollama" || p === "openai-compatible" ? "local" : "none"
  return { provider, model: llm?.model ?? "", baseUrl: llm?.baseUrl ?? "" }
}
