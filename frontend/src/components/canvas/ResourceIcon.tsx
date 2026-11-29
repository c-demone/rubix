import { useEffect, useState } from "react"
import { GLYPH, KIND_COLOR, KIND_LABEL, type IconKind } from "./iconKinds"

// public/azure-icons/manifest.json maps IconKind -> file name. Optional.
let manifest: Promise<Partial<Record<IconKind, string>>> | undefined
function loadManifest() {
  manifest ??= fetch("/azure-icons/manifest.json")
    .then((r) => (r.ok ? r.json() : {}))
    .catch(() => ({}))
  return manifest
}

/** The icon in a node corner: official Azure SVG when available, glyph otherwise. */
export function ResourceIcon({ kind, size = 26 }: { kind: IconKind; size?: number }) {
  const [file, setFile] = useState<string>()
  useEffect(() => {
    let live = true
    loadManifest().then((m) => live && setFile(m[kind]))
    return () => { live = false }
  }, [kind])

  return (
    <span className="rx-ico" style={{ width: size, height: size, ["--c" as string]: KIND_COLOR[kind] }} title={KIND_LABEL[kind]}>
      {file ? (
        <img src={`/azure-icons/${file}`} alt="" width={size - 6} height={size - 6} draggable={false} />
      ) : (
        <svg viewBox="0 0 24 24" width={size * 0.62} height={size * 0.62} aria-hidden dangerouslySetInnerHTML={{ __html: GLYPH[kind] }} />
      )}
    </span>
  )
}
