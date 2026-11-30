import { useEffect, useState } from "react"
import { useSettings, type IconSetId, type LlmProvider } from "../../state/settings"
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

export function SettingsDialog({ onClose }: { onClose: () => void }) {
  const { iconSet, setIconSet, llm, setLlm } = useSettings()
  const azure = useAzurePackInstalled()

  return (
    <div className="rx-modal" role="dialog" aria-modal="true" aria-label="Settings">
      <div className="rx-modal__card">
        <header><h2>Settings</h2><button className="rx-x" onClick={onClose} aria-label="Close">✕</button></header>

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
