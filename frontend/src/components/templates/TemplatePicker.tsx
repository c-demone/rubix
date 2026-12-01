import { useEffect, useState } from "react"
import { getBackend, listTemplates, type TemplateInfo } from "../../lib/api"
import { useMoney } from "../../lib/money"
import "../panels.css"

interface Props {
  onPick: (t: TemplateInfo) => void
  /** Present when a diagram is already open, so the picker can be dismissed. */
  onClose?: () => void
}

/** Modal list of starter diagrams from the backend. The HPC cluster comes first. */
export function TemplatePicker({ onPick, onClose }: Props) {
  const [items, setItems] = useState<TemplateInfo[]>()
  const [error, setError] = useState<string>()
  const money = useMoney()

  useEffect(() => {
    getBackend().then(listTemplates).then(setItems).catch((e) => setError(String(e.message ?? e)))
  }, [])

  return (
    <div className="rx-modal" role="dialog" aria-modal="true" aria-label="Choose a template">
      <div className="rx-modal__card rx-tpl">
        <header>
          <h2>Start from a template</h2>
          {onClose && <button className="rx-x" onClick={onClose} aria-label="Close">✕</button>}
        </header>
        {error && <p className="rx-err">Could not reach the Rubix backend: {error}</p>}
        {!items && !error && <p className="dim">Loading…</p>}
        <div className="rx-tpl__grid">
          {items?.map((t) => (
            <button key={t.id} className="rx-tpl__item" onClick={() => onPick(t)}>
              <b>{t.name}</b>
              <span>{t.description}</span>
              <small>
                {t.diagram.resources.length} resources · {t.approx_monthly_usd ? `~${money(t.approx_monthly_usd)}/mo` : "free"}
                {t.needs.length > 0 && <> · you fill in: {t.needs.join(", ")}</>}
              </small>
              <em>{t.tags.map((g) => `#${g}`).join(" ")}</em>
            </button>
          ))}
        </div>
      </div>
    </div>
  )
}
