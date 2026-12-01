import { useMemo, useState, type FormEvent } from "react"
import type { MethodInfo, MethodParam, Provider } from "../../lib/api"
import { useConnections } from "../../state/connections"
import "../panels.css"

const GUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

/** Only Azure has a compiler today; AWS and GCP methods exist but are hidden until theirs land. */
const PROVIDER: Provider = "azure"

/** Badge for how much a method exposes if the machine is compromised. */
function strengthBadge(m: MethodInfo) {
  if (m.recommended) return <em className="rx-mbadge ok">Recommended</em>
  if (m.strength === "stored-key") return <em className="rx-mbadge">Key in keychain</em>
  if (m.strength === "stored-secret") return <em className="rx-mbadge warn">Discouraged</em>
  return <em className="rx-mbadge">No stored secret</em>
}

/** "set to true to enable" in the help text marks a yes/no parameter. */
const isFlag = (p: MethodParam) => /set to true/i.test(p.help ?? "")
/** A parameter that takes a file's bytes, base64-encoded (certificates). */
const isFile = (p: MethodParam) => /base64/i.test(p.label)

function readBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const r = new FileReader()
    r.onload = () => resolve(String(r.result).replace(/^data:[^,]*,/, ""))
    r.onerror = () => reject(r.error)
    r.readAsDataURL(file)
  })
}

/**
 * "Add connection" form, generated from GET /auth/methods. Secret values live
 * only in this component's state until they are posted to rubixd, which puts
 * them in the OS keychain; nothing secret is persisted in the app.
 */
export function AddConnectionDialog({ onClose }: { onClose: () => void }) {
  const { methods, add, signIn, test } = useConnections()
  const options = useMemo(() => methods.filter((m) => m.provider === PROVIDER && m.name !== "demo"), [methods])

  const [method, setMethod] = useState(options[0]?.name ?? "")
  const [name, setName] = useState("")
  const [tenant, setTenant] = useState("")
  const [scope, setScope] = useState("")
  const [params, setParams] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  const m = options.find((o) => o.name === method)
  const setParam = (k: string, v: string) => setParams((p) => ({ ...p, [k]: v }))

  const problems = [
    !name.trim() && "a name",
    !GUID.test(tenant.trim()) && "a tenant ID (GUID)",
    !GUID.test(scope.trim()) && "a subscription ID (GUID)",
    ...(m?.params.filter((p) => p.required && !params[p.key]?.trim()).map((p) => p.label.toLowerCase()) ?? []),
  ].filter(Boolean) as string[]

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!m || problems.length) return
    setBusy(true)
    setError(undefined)
    try {
      // Only this method's params, so a value typed under another method is never sent.
      const sent = Object.fromEntries(m.params.map((p) => [p.key, params[p.key]?.trim() ?? ""]).filter(([, v]) => v))
      const c = await add({ name: name.trim(), provider: PROVIDER, method: m.name, tenant: tenant.trim(), scope: scope.trim(), params: sent })
      setParams({}) // drop secrets from memory as soon as the keychain has them
      onClose()
      void (m.interactive ? signIn(c.id) : test(c.id))
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
      setBusy(false)
    }
  }

  return (
    <div className="rx-modal" role="dialog" aria-modal="true" aria-label="Add connection" onKeyDown={(e) => e.key === "Escape" && onClose()}>
      <form className="rx-modal__card rx-addconn" onSubmit={submit} autoComplete="off">
        <header><h2>Add connection</h2><button type="button" className="rx-x" onClick={onClose} aria-label="Close">✕</button></header>

        <h3>Cloud</h3>
        <div className="rx-addconn__clouds">
          <span className="rx-chip on" style={{ ["--c" as string]: "var(--azure-text)" }}>Azure</span>
          <span className="rx-chip" title="AWS and GCP deploys arrive after V1">AWS · later</span>
          <span className="rx-chip" title="AWS and GCP deploys arrive after V1">GCP · later</span>
        </div>

        <h3>How to sign in</h3>
        {options.length === 0 && <p className="rx-warn">The backend offered no Azure sign-in methods.</p>}
        {options.map((o) => (
          <label key={o.name} className={"rx-radio rx-method" + (o.name === method ? " on" : "")}>
            <input type="radio" name="method" checked={o.name === method} onChange={() => setMethod(o.name)} />
            <span><b>{o.label} {strengthBadge(o)}</b><small>{o.description}</small></span>
          </label>
        ))}

        <h3>Target</h3>
        <label className="rx-field">Name
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="e.g. Personal subscription" autoFocus />
        </label>
        <div className="rx-addconn__two">
          <label className="rx-field">Tenant ID
            <input value={tenant} onChange={(e) => setTenant(e.target.value)} placeholder="00000000-0000-0000-0000-000000000000"
              spellCheck={false} aria-invalid={tenant !== "" && !GUID.test(tenant.trim())} />
          </label>
          <label className="rx-field">Subscription ID
            <input value={scope} onChange={(e) => setScope(e.target.value)} placeholder="00000000-0000-0000-0000-000000000000"
              spellCheck={false} aria-invalid={scope !== "" && !GUID.test(scope.trim())} />
          </label>
        </div>
        <p className="dim">Find both with <code>az account show</code> or in the portal under Subscriptions. Every run checks that the signed-in identity matches them.</p>

        {m && m.params.length > 0 && <h3>{m.label}</h3>}
        {m?.params.map((p) => isFlag(p) ? (
          <label key={p.key} className="rx-radio">
            <input type="checkbox" checked={params[p.key] === "true"} onChange={(e) => setParam(p.key, e.target.checked ? "true" : "")} />
            <span><b>{p.label}</b></span>
          </label>
        ) : isFile(p) ? (
          <label key={p.key} className="rx-field">{p.label.replace(/,?\s*base64/i, "")}{p.required ? "" : " (optional)"}
            <input type="file" accept=".pfx,.p12" onChange={async (e) => {
              const f = e.target.files?.[0]
              setParam(p.key, f ? await readBase64(f) : "")
            }} />
            <small className="dim">Read here, sent once to the OS keychain.</small>
          </label>
        ) : (
          <label key={p.key} className="rx-field">{p.label}{p.required ? "" : " (optional)"}
            <input type={p.secret ? "password" : "text"} value={params[p.key] ?? ""} spellCheck={false}
              autoComplete={p.secret ? "new-password" : "off"} onChange={(e) => setParam(p.key, e.target.value)} />
            {p.secret && <small className="dim">Stored in the OS keychain, never on disk or in the app.</small>}
            {!p.secret && p.help && <small className="dim">{p.help}</small>}
          </label>
        ))}

        {error && <p className="rx-err">{error}</p>}
        <footer className="rx-addconn__foot">
          {problems.length > 0 && <span className="dim">Needs {problems.join(", ")}.</span>}
          <span className="sp" />
          <button type="button" className="rx-btn" onClick={onClose}>Cancel</button>
          <button type="submit" className="rx-btn apply" disabled={busy || !m || problems.length > 0}>
            {busy ? "Saving…" : m?.interactive ? "Add and sign in" : "Add connection"}
          </button>
        </footer>
      </form>
    </div>
  )
}
