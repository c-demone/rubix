import { formatMoney, USD_TO_CAD } from "../../lib/money"
import { useSettings, type Theme, type Currency, type IconSetId, type LineLabels, type LlmProvider } from "../../state/settings"
import { GLYPH, type IconKind } from "../canvas/iconKinds"
import { IconPackSection } from "./IconPackSection"
import { copyDiagnostics } from "../../lib/diagnostics"
import { useState } from "react"
import { EngineTab } from "./EngineTab"
import "../panels.css"

const PREVIEW: IconKind[] = ["vm", "vnet", "nsg", "disk", "lb"]

const SETS: { id: IconSetId; label: string; note: string }[] = [
  { id: "generic", label: "Generic (default)", note: "One clean set that works for any cloud." },
  { id: "azure", label: "Azure", note: "Official Azure icons where installed, generic for the rest." },
]

const LINE_LABELS: { id: LineLabels; label: string; note: string }[] = [
  { id: "ports", label: "Ports", note: "tcp/80 on a load balancer's lines, 443 to storage; nothing on other lines" },
  { id: "relationship", label: "Connection names", note: "reads from, protected by…: handy while building" },
  { id: "off", label: "None", note: "Hover a line to see what it is" },
]

const CURRENCIES: { id: Currency; label: string }[] = [
  { id: "CAD", label: "Canadian dollar (CAD)" },
  { id: "USD", label: "US dollar (USD)" },
]

export type SettingsTab = "general" | "engine" | "state" | "appearance" | "help"

const SETTINGS_TABS: { id: SettingsTab; label: string }[] = [
  { id: "general", label: "General" },
  { id: "engine", label: "Engine" },
  { id: "state", label: "State" },
  { id: "appearance", label: "Appearance" },
  { id: "help", label: "Help" },
]

const THEMES: { id: Theme; label: string }[] = [
  { id: "dark", label: "Dark" },
  { id: "light", label: "Light" },
]

export function SettingsDialog({ onClose, onOpenConnections, initialTab = "general" }: { onClose: () => void; onOpenConnections: () => void; initialTab?: SettingsTab }) {
  const [tab, setTab] = useState<SettingsTab>(initialTab)
  return (
    <div className="rx-modal" role="dialog" aria-modal="true" aria-label="Settings">
      <div className="rx-modal__card rx-settings">
        <header><h2>Settings</h2><button className="rx-x" onClick={onClose} aria-label="Close">✕</button></header>
        <div className="rx-settings__body">
          <nav className="rx-settings__tabs" role="tablist" aria-orientation="vertical">
            {SETTINGS_TABS.map((t) => (
              <button key={t.id} role="tab" aria-selected={tab === t.id} className={tab === t.id ? "on" : ""} onClick={() => setTab(t.id)}>{t.label}</button>
            ))}
          </nav>
          <div className="rx-settings__page" role="tabpanel" aria-label={SETTINGS_TABS.find((t) => t.id === tab)?.label}>
            {tab === "general" && <GeneralTab onOpenConnections={onOpenConnections} />}
            {tab === "engine" && <EngineTab />}
            {tab === "state" && <StateTab />}
            {tab === "appearance" && <AppearanceTab />}
            {tab === "help" && <HelpTab />}
          </div>
        </div>
      </div>
    </div>
  )
}

function GeneralTab({ onOpenConnections }: { onOpenConnections: () => void }) {
  const { llm, setLlm, currency, setCurrency, lineLabels, setLineLabels, keepVersions, setKeepVersions } = useSettings()
  return (
    <>
      <h3>Deploy</h3>
      <p className="dim">Sign-in, subscriptions and SSH keys are set per connection.</p>
      <button className="rx-btn" onClick={onOpenConnections}>Open Connections</button>

      <h3>Currency</h3>
      {CURRENCIES.map((c) => (
        <label key={c.id} className="rx-radio">
          <input type="radio" name="currency" checked={currency === c.id} onChange={() => setCurrency(c.id)} />
          <span><b>{c.label}</b><small>e.g. {formatMoney(900, c.id)}/mo</small></span>
        </label>
      ))}
      <p className="dim">Prices come from Azure's public price list in this currency. Offline, Rubix falls back to USD list prices converted at {USD_TO_CAD}.</p>

      <h3>Deployed versions kept</h3>
      <label className="rx-field-inline">
        <input type="number" min={1} max={100} value={keepVersions} onChange={(e) => setKeepVersions(Number(e.target.value))} aria-label="Deployed versions kept" />
        <span className="dim">per diagram, for rollback (1–100). Each successful deploy that changes the design adds one; the oldest goes first.</span>
      </label>

      <h3>Line labels</h3>
      {LINE_LABELS.map((l) => (
        <label key={l.id} className="rx-radio">
          <input type="radio" name="linelabels" checked={lineLabels === l.id} onChange={() => setLineLabels(l.id)} />
          <span><b>{l.label}</b><small>{l.note}</small></span>
        </label>
      ))}

      <h3>Assistant (LLM)</h3>
      <label className="rx-field">Provider
        <select value={llm.provider} onChange={(e) => setLlm({ provider: e.target.value as LlmProvider })}>
          <option value="none">Off</option>
          <option value="anthropic">Anthropic (Claude)</option>
          <option value="openai-compatible">OpenAI-compatible endpoint</option>
          <option value="ollama">Ollama (local)</option>
        </select>
      </label>
      {llm.provider !== "none" && (
        <>
          <label className="rx-field">Model
            <input value={llm.model} onChange={(e) => setLlm({ model: e.target.value })} placeholder="model id" />
          </label>
          {llm.provider !== "anthropic" && (
            <label className="rx-field">Base URL
              <input value={llm.baseUrl} onChange={(e) => setLlm({ baseUrl: e.target.value })} placeholder="http://localhost:11434" />
            </label>
          )}
          <p className="dim">The API key is stored in your OS keychain by the backend, never in these settings. (Key entry arrives with the assistant backend.)</p>
        </>
      )}
    </>
  )
}

function StateTab() {
  return (
    <>
      <h3>Where state is kept</h3>
      <p><b>On this computer, encrypted.</b> One state per diagram and connection in Rubix's data folder, encrypted with AES-256-GCM. The key is in your OS keychain, so only you, on this computer, can read it.</p>
      <p className="dim">State holds secrets (generated passwords, storage keys), so Rubix never keeps it in plain text, backups included. If this computer's keychain is lost, so is the state: shared state in Azure Storage, with its key in an Azure Key Vault, comes in a later release.</p>
      <p className="dim">From the command line: <code>rubixd state list</code>, and <code>rubixd state pull &lt;key&gt; --decrypt</code> for break-glass.</p>
    </>
  )
}

function AppearanceTab() {
  const { iconSet, setIconSet, theme, setTheme } = useSettings()
  return (
    <>
      <h3>Theme</h3>
      {THEMES.map((t) => (
        <label key={t.id} className="rx-radio">
          <input type="radio" name="theme" checked={theme === t.id} onChange={() => setTheme(t.id)} />
          <span><b>{t.label}</b></span>
        </label>
      ))}

      <h3>Icons</h3>
      {SETS.map((s) => (
        <label key={s.id} className="rx-radio">
          <input type="radio" name="iconset" checked={iconSet === s.id} onChange={() => setIconSet(s.id)} />
          <span><b>{s.label}</b><small>{s.note}</small></span>
          {s.id === "generic" && (
            <span className="rx-prev">{PREVIEW.map((k) => (
              <svg key={k} viewBox="0 0 24 24" width="18" height="18" dangerouslySetInnerHTML={{ __html: GLYPH[k] }} />
            ))}</span>
          )}
        </label>
      ))}
      <IconPackSection />
    </>
  )
}

function HelpTab() {
  return (
    <>
      <h3>Diagnostics</h3>
      <p className="dim">For a bug report: versions, connections, recent runs and this diagram, with secrets removed and IDs and emails masked. Also in Help › Copy Diagnostics.</p>
      <button className="rx-btn" onClick={() => void copyDiagnostics()}>Copy diagnostics</button>
    </>
  )
}
