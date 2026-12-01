import { useEffect, useState } from "react"
import { getBackend, getDefaultSshKey } from "../../lib/api"
import { formatMoney, USD_TO_CAD } from "../../lib/money"
import { isSshPublicKey, keyLabel } from "../../lib/sshKey"
import { useSettings, type Currency, type IconSetId, type LlmProvider } from "../../state/settings"
import { GLYPH, type IconKind } from "../canvas/iconKinds"
import "../panels.css"

const PREVIEW: IconKind[] = ["vm", "vnet", "nsg", "disk", "lb"]

function useAzurePackInstalled() {
  const [ok, setOk] = useState<boolean>()
  useEffect(() => {
    fetch(`${import.meta.env.BASE_URL}azure-icons/manifest.json`).then((r) => setOk(r.ok)).catch(() => setOk(false))
  }, [])
  return ok
}

const SETS: { id: IconSetId; label: string; note: string }[] = [
  { id: "generic", label: "Generic (default)", note: "One clean set that works for any cloud." },
  { id: "azure", label: "Azure", note: "Official Azure icons where installed, generic for the rest." },
]

const CURRENCIES: { id: Currency; label: string }[] = [
  { id: "CAD", label: "Canadian dollar (CAD)" },
  { id: "USD", label: "US dollar (USD)" },
]

/** SSH key field with a button that reads ~/.ssh/*.pub through the backend. */
function SshKeyField() {
  const { sshPublicKey, setSshPublicKey } = useSettings()
  const [draft, setDraft] = useState(sshPublicKey)
  const [note, setNote] = useState<{ kind: "ok" | "err"; text: string }>()

  const valid = draft.trim() === "" || isSshPublicKey(draft)
  function commit(v: string) {
    setDraft(v)
    if (v.trim() === "" || isSshPublicKey(v)) setSshPublicKey(v)
  }

  async function loadDefault() {
    try {
      const { path, key } = await getDefaultSshKey(await getBackend())
      commit(key)
      setNote({ kind: "ok", text: `Loaded ${path}` })
    } catch (e) {
      setNote({ kind: "err", text: e instanceof Error ? e.message : String(e) })
    }
  }

  return (
    <>
      <label className="rx-field">SSH public key
        <textarea className="rx-key" rows={3} spellCheck={false} value={draft} placeholder="ssh-ed25519 AAAA… you@host"
          onChange={(e) => commit(e.target.value)} aria-invalid={!valid} />
      </label>
      <div className="rx-key__row">
        <button className="rx-btn" onClick={loadDefault}>Use ~/.ssh key</button>
        {!valid && <span className="rx-err">Not an OpenSSH public key. Paste the contents of a .pub file, never the private key.</span>}
        {valid && note && <span className={note.kind === "ok" ? "rx-ok" : "rx-warn"}>{note.text}</span>}
        {valid && !note && sshPublicKey && <span className="dim">{keyLabel(sshPublicKey)}</span>}
      </div>
      <p className="dim">Used for Linux VMs whose diagram has no key of its own. Sent to Terraform as TF_VAR_admin_ssh_public_key; only the public key is ever read.</p>
    </>
  )
}

export function SettingsDialog({ onClose }: { onClose: () => void }) {
  const { iconSet, setIconSet, llm, setLlm, currency, setCurrency } = useSettings()
  const azure = useAzurePackInstalled()

  return (
    <div className="rx-modal" role="dialog" aria-modal="true" aria-label="Settings">
      <div className="rx-modal__card">
        <header><h2>Settings</h2><button className="rx-x" onClick={onClose} aria-label="Close">✕</button></header>

        <section>
          <h3>Deploy</h3>
          <SshKeyField />
        </section>

        <section>
          <h3>Currency</h3>
          {CURRENCIES.map((c) => (
            <label key={c.id} className="rx-radio">
              <input type="radio" name="currency" checked={currency === c.id} onChange={() => setCurrency(c.id)} />
              <span><b>{c.label}</b><small>e.g. {formatMoney(900, c.id)}/mo</small></span>
            </label>
          ))}
          <p className="dim">Estimates are converted from USD list prices at a fixed {USD_TO_CAD} until live pricing lands.</p>
        </section>

        <section>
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
          {iconSet === "azure" && azure === false && (
            <p className="rx-warn">Azure icon pack not installed, so generic icons are shown. See public/azure-icons/README.md.</p>
          )}
        </section>

        <section>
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
        </section>
      </div>
    </div>
  )
}
