import { formatMoney, USD_TO_CAD } from "../../lib/money"
import { useUpdates } from "../../state/updates"
import { statusText } from "../../lib/updates"
import { useSettings, type Theme, type Currency, type IconSetId, type LineLabels } from "../../state/settings"
import { GLYPH, type IconKind } from "../canvas/iconKinds"
import { IconPackSection } from "./IconPackSection"
import { copyDiagnostics } from "../../lib/diagnostics"
import { useState } from "react"
import { useEngine } from "../../state/engine"
import { EngineTab } from "./EngineTab"
import { PacksTab } from "./PacksTab"
import { AssistantTab } from "./AssistantTab"
import { TagsTab } from "./TagsTab"
import { StateNow } from "./StateNow"
import { useDiagram } from "../../state/diagram"
import type { StateLocation } from "../../types/ir"
import { Modal } from "../shell/Modal"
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

export type SettingsTab = "general" | "engine" | "state" | "tags" | "packs" | "assistant" | "appearance" | "help"

const SETTINGS_TABS: { id: SettingsTab; label: string }[] = [
  { id: "general", label: "General" },
  { id: "engine", label: "Engine" },
  { id: "state", label: "State" },
  { id: "tags", label: "Tags" },
  { id: "packs", label: "Rule packs" },
  { id: "assistant", label: "Assistant" },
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
    <Modal aria-label="Settings" onClose={onClose}>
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
            {tab === "tags" && <TagsTab />}
            {tab === "packs" && <PacksTab />}
            {tab === "assistant" && <AssistantTab />}
            {tab === "appearance" && <AppearanceTab />}
            {tab === "help" && <HelpTab />}
          </div>
        </div>
      </div>
    </Modal>
  )
}

function Updates() {
  const auto = useSettings((s) => s.autoUpdate)
  const setAuto = useSettings((s) => s.setAutoUpdate)
  const status = useUpdates((s) => s.status)
  const u = window.rubix?.updates
  if (!u) return <><h3>Updates</h3><p className="dim">Updates come with the desktop app.</p></>
  const busy = status?.state === "checking" || status?.state === "downloading"
  return (
    <>
      <h3>Updates</h3>
      <label className="rx-radio"><input type="checkbox" checked={auto} onChange={(e) => setAuto(e.target.checked)} /> Check for updates automatically</label>
      <div className="rx-field-inline">
        <button className="rx-btn" disabled={busy || status?.mode === "off"} onClick={() => void u.check().then(useUpdates.getState().set)}>Check now</button>
        {status && <span className="dim" role="status">{statusText(status)}</span>}
      </div>
      <p className="dim">{status?.mode === "install"
        ? "New versions download in the background and install when you restart Rubix. Your settings, connections and diagrams stay."
        : "Rubix tells you when a new version is out and opens its download page; install it over this one and your settings, connections and diagrams stay."}</p>
    </>
  )
}

/** Demo mode: a restart, because the simulated backend is a separate one with its own data folder. */
function DemoMode() {
  const on = useEngine((s) => !!s.status?.demo)
  const set = window.rubix?.setDemo
  if (!on && !set) return null
  return (
    <>
      <h3>Demo mode</h3>
      <p className="dim">{on
        ? "Rubix is in demo mode: sign-in and deploys are simulated, and nothing is created. Your own connections are back when you leave."
        : "Try everything without an Azure account. Sign-in and deploys are simulated, and nothing is created. It lasts until you close Rubix."}</p>
      {set && <button className="rx-btn" onClick={() => set(!on)}>{on ? "Leave demo mode" : "Restart in demo mode"}</button>}
    </>
  )
}

function GeneralTab({ onOpenConnections }: { onOpenConnections: () => void }) {
  const { currency, setCurrency, lineLabels, setLineLabels, keepVersions, setKeepVersions } = useSettings()
  return (
    <>
      <Updates />

      <h3>Deploy</h3>
      <p className="dim">Sign-in, subscriptions and SSH keys are set per connection.</p>
      <button className="rx-btn" onClick={onOpenConnections}>Open Connections</button>

      <DemoMode />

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

    </>
  )
}

function StateTab() {
  const { prodSharedState, setProdSharedState } = useSettings()
  const loc = useDiagram((s) => s.diagram?.metadata.state)
  const hasDiagram = useDiagram((s) => !!s.diagram)
  return (
    <>
      <h3>This diagram</h3>
      {!hasDiagram ? <p className="dim">Open a diagram to choose where its state is kept.</p>
        : <StateLocationForm key={JSON.stringify(loc ?? null)} loc={loc} />}
      {hasDiagram && <StateNow key={JSON.stringify(loc ?? null)} />}

      <h3>Production</h3>
      <label className="rx-radio">
        <input type="checkbox" checked={prodSharedState} onChange={(e) => setProdSharedState(e.target.checked)} />
        <span><b>Production diagrams must use shared state</b><small>Off: Review warns when a production diagram keeps its state only on this computer. On: its Deploy is refused until it has an Azure location.</small></span>
      </label>

      <h3>How it's protected</h3>
      <p className="dim">State holds secrets, so Rubix never keeps it in plain text, backups included: AES-256-GCM with a fresh key each time it's saved, wrapped by a key in your OS keychain (this computer) or in Azure Key Vault (shared). From the command line: <code>rubixd state list</code>, and <code>rubixd state pull &lt;key&gt; --decrypt</code> for break-glass.</p>
    </>
  )
}

const ACCOUNT = /^[a-z0-9]{3,24}$/
const CONTAINER = /^[a-z0-9](?!.*--)[a-z0-9-]{1,61}[a-z0-9]$/
const VAULT_KEY = /^https:\/\/[a-z0-9-]{3,24}\.vault\.(azure\.net|azure\.cn|usgovcloudapi\.net)\/keys\/[A-Za-z0-9-]{1,127}(\/[0-9a-f]{32})?$/

/** Where the open diagram's state is kept: this computer, or an Azure container with a Key Vault key. Saved in the .rbx (names only). */
function StateLocationForm({ loc }: { loc?: StateLocation }) {
  const [shared, setShared] = useState(!!loc)
  const [account, setAccount] = useState(loc?.account ?? "")
  const [container, setContainer] = useState(loc?.container ?? "")
  const [key, setKey] = useState(loc?.key ?? "")
  const errors = shared ? [
    !ACCOUNT.test(account) && "Storage account: 3–24 lowercase letters and digits.",
    !CONTAINER.test(container) && "Container: 3–63 lowercase letters, digits and single dashes.",
    !VAULT_KEY.test(key) && "Key: a Key Vault key ID, like https://kv-state.vault.azure.net/keys/team-hpc.",
  ].filter(Boolean) as string[] : []
  const next: StateLocation | undefined = shared ? { store: "azure", account, container, key } : undefined
  const changed = JSON.stringify(next ?? null) !== JSON.stringify(loc ?? null)
  const save = () => useDiagram.getState().edit(next ? "Keep state in Azure Storage" : "Keep state on this computer",
    (d) => ({ ...d, metadata: { ...d.metadata, state: next } }))
  return (
    <>
      <label className="rx-radio">
        <input type="radio" name="statewhere" checked={!shared} onChange={() => setShared(false)} />
        <span><b>On this computer</b><small>Encrypted, key in your OS keychain. Only you, here, can deploy this diagram's resources.</small></span>
      </label>
      <label className="rx-radio">
        <input type="radio" name="statewhere" checked={shared} onChange={() => setShared(true)} />
        <span><b>Shared, in Azure Storage</b><small>One encrypted blob per diagram, locked during runs; anyone with the storage role and the Key Vault key's crypto role can deploy it.</small></span>
      </label>
      {shared && (
        <>
          <label className="rx-field">Storage account<input value={account} onChange={(e) => setAccount(e.target.value.trim())} placeholder="stteamstate" /></label>
          <label className="rx-field">Container<input value={container} onChange={(e) => setContainer(e.target.value.trim())} placeholder="team-hpc" /></label>
          <label className="rx-field">Key Vault key<input value={key} onChange={(e) => setKey(e.target.value.trim())} placeholder="https://kv-state.vault.azure.net/keys/team-hpc" /></label>
          <p className="dim">The connection deploying needs <b>Storage Blob Data Contributor</b> on the container and <b>Key Vault Crypto User</b> on the key. State already on this computer moves there on the next run.</p>
        </>
      )}
      {errors.map((e) => <p key={e} className="rx-warn">{e}</p>)}
      <button className="rx-btn" disabled={!changed || errors.length > 0} onClick={save}>Save to diagram</button>
    </>
  )
}

function AppearanceTab() {
  const { iconSet, setIconSet, theme, setTheme, categoryColours, setCategoryColours } = useSettings()
  return (
    <>
      <h3>Theme</h3>
      {THEMES.map((t) => (
        <label key={t.id} className="rx-radio">
          <input type="radio" name="theme" checked={theme === t.id} onChange={() => setTheme(t.id)} />
          <span><b>{t.label}</b></span>
        </label>
      ))}

      <h3>Box colours</h3>
      <label className="rx-radio">
        <input type="checkbox" checked={categoryColours} onChange={(e) => setCategoryColours(e.target.checked)} />
        <span><b>Colour boxes by category</b><small>Networking, compute, storage, data, security and management each get a thin edge and a faint tint. The <i>Colours</i> chip in the canvas corner explains them.</small></span>
      </label>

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
