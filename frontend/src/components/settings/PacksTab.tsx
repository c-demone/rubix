import { useEffect, useRef, useState } from "react"
import { getBackend, getPacks, installPack, removePack, setPackEnabled, type PackInfo } from "../../lib/api"
import { useDiagram } from "../../state/diagram"
import { useSchema } from "../../state/schema"

const SOURCE: Record<PackInfo["source"], string> = { builtin: "Built in", institution: "Institution", user: "Yours" }

/** Review runs again so the new set of rules shows at once. */
function rerunReview() {
  const d = useDiagram.getState().diagram
  if (d) useSchema.getState().validate(d)
}

function base64(buf: ArrayBuffer): string {
  let s = ""
  const bytes = new Uint8Array(buf)
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}

/** Settings › Rule packs: the built-in pack, institution packs (always on), and packs you add. */
export function PacksTab() {
  const [packs, setPacks] = useState<PackInfo[] | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const file = useRef<HTMLInputElement>(null)

  const run = async (fn: () => Promise<PackInfo[] | void>) => {
    setBusy(true)
    setError(null)
    try {
      const list = await fn()
      setPacks(list ?? await getPacks(await getBackend()))
      rerunReview()
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }
  useEffect(() => {
    let live = true
    void (async () => {
      try {
        const list = await getPacks(await getBackend())
        if (live) setPacks(list)
      } catch (e) {
        if (live) setError((e as Error).message)
      }
    })()
    return () => { live = false }
  }, [])

  const add = async (f: File) => run(async () => {
    await installPack(await getBackend(), f.name, base64(await f.arrayBuffer()))
  })

  return (
    <>
      <h3>Rule packs</h3>
      <p className="dim">Review checks every diagram against these. A pack is a YAML file of rules written in CEL; see <i>Writing rules</i> in the docs.</p>
      {packs?.map((p) => (
        <div key={p.source + p.slug} className="rx-pack">
          <label className="rx-radio">
            <input type="checkbox" checked={p.enabled} disabled={p.locked || busy}
              onChange={(e) => void run(async () => setPackEnabled(await getBackend(), p.slug, e.target.checked))} />
            <span>
              <b>{p.name}{p.version ? ` ${p.version}` : ""}</b>
              <small>{SOURCE[p.source]} · {p.rules} rule{p.rules === 1 ? "" : "s"}{p.description ? ` · ${p.description}` : ""}</small>
            </span>
          </label>
          {p.source === "user" && <button className="rx-btn" disabled={busy} onClick={() => void run(async () => removePack(await getBackend(), p.slug))}>Remove</button>}
          {p.error && <p className="rx-warn">Not loaded: {p.error}</p>}
        </div>
      ))}
      {error && <p className="rx-warn">{error}</p>}
      <input ref={file} type="file" accept=".yaml,.yml,.zip" hidden
        onChange={(e) => { const f = e.target.files?.[0]; e.target.value = ""; if (f) void add(f) }} />
      <button className="rx-btn" disabled={busy} onClick={() => file.current?.click()}>Add pack…</button>
      <p className="dim">A .yaml file, or a .zip with one in it. Rubix checks it first and says what's wrong if it can't load. Institution packs come from a folder your administrator manages and can't be turned off here.</p>
    </>
  )
}
