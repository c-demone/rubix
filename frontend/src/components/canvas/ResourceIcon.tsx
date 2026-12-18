import { useEffect } from "react"
import { useIcons } from "../../state/icons"
import { useSettings } from "../../state/settings"
import { GLYPH, KIND_COLOR, KIND_LABEL, type IconKind } from "./iconKinds"

/**
 * The icon in a node corner. The default "generic" set is the built-in glyphs and
 * suits any cloud. The "azure" set uses Microsoft's icons from the pack the user
 * downloaded or imported (Settings › Appearance), scaled evenly and otherwise
 * untouched, and falls back to the glyph for anything the pack lacks.
 */
export function ResourceIcon({ kind, size = 26 }: { kind: IconKind; size?: number }) {
  const iconSet = useSettings((s) => s.iconSet)
  const url = useIcons((s) => s.urls[kind])
  const loaded = useIcons((s) => s.loaded)
  useEffect(() => {
    if (iconSet === "azure" && !loaded) void useIcons.getState().load()
  }, [iconSet, loaded])

  return (
    <span className="rx-ico" style={{ width: size, height: size, ["--c" as string]: KIND_COLOR[kind] }} title={KIND_LABEL[kind]}>
      {iconSet === "azure" && url ? (
        <img src={url} alt="" width={size - 6} height={size - 6} draggable={false} style={{ objectFit: "contain" }} />
      ) : (
        <svg viewBox="0 0 24 24" width={size * 0.62} height={size * 0.62} aria-hidden dangerouslySetInnerHTML={{ __html: GLYPH[kind] }} />
      )}
    </span>
  )
}
