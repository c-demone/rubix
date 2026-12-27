import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent } from "react"
import { editBox } from "../../state/edit"
import { connectOptions, descendants, moveOptions, routeAllOptions, routeAllTo } from "../../lib/ops"
import { useDiagram } from "../../state/diagram"
import { hasGroup, resourceGroupOf } from "../../lib/grants"
import { groups, inheritedGroup } from "../../lib/groups"
import { useSchema } from "../../state/schema"
import { useDiagramConnection } from "../../state/connections"
import { useTerminal } from "../../state/terminal"
import { canEnd, useConnectivity } from "../../state/connectivity"
import "./menu.css"

export interface MenuAt { x: number; y: number; id: string }

interface Item {
  label: string
  hint?: string
  danger?: boolean
  disabled?: boolean
  /** Shown instead of the label's tooltip when disabled. */
  why?: string
  run?: () => void
  sub?: Item[]
}

const MOD = /darwin|mac/i.test(window.rubix?.platform ?? navigator.platform) ? "⌘" : "Ctrl+"

/** Keeps a menu panel inside the window. */
function useClamp(ref: React.RefObject<HTMLDivElement | null>, x: number, y: number) {
  const [pos, setPos] = useState({ x, y })
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const { width, height } = el.getBoundingClientRect()
    setPos({ x: Math.min(x, window.innerWidth - width - 8), y: Math.min(y, window.innerHeight - height - 8) })
  }, [ref, x, y])
  return pos
}

/** Arrow keys move between items; Right opens a submenu, Left closes it. */
function onArrows(e: KeyboardEvent<HTMLDivElement>, back?: () => void) {
  const items = [...e.currentTarget.querySelectorAll<HTMLButtonElement>(":scope > button:not(:disabled)")]
  const i = items.indexOf(document.activeElement as HTMLButtonElement)
  if (e.key === "ArrowDown") { e.preventDefault(); items[(i + 1) % items.length]?.focus() }
  else if (e.key === "ArrowUp") { e.preventDefault(); items[(i - 1 + items.length) % items.length]?.focus() }
  else if (e.key === "ArrowLeft" && back) { e.preventDefault(); e.stopPropagation(); back() }
}

function Panel({ items, x, y, onClose, back, label }: {
  items: Item[]; x: number; y: number; onClose: () => void; back?: () => void; label: string
}) {
  const ref = useRef<HTMLDivElement>(null)
  const pos = useClamp(ref, x, y)
  const [open, setOpen] = useState<{ i: number; x: number; y: number } | null>(null)

  useEffect(() => { ref.current?.querySelector<HTMLButtonElement>("button:not(:disabled)")?.focus() }, [])

  const openSub = (i: number, el: HTMLElement) => {
    const r = el.getBoundingClientRect()
    const right = r.right + 4 + 240 < window.innerWidth
    setOpen({ i, x: right ? r.right + 4 : r.left - 244, y: r.top - 5 })
  }

  return (
    <>
      <div ref={ref} className="rx-menu" role="menu" aria-label={label} style={{ left: pos.x, top: pos.y }}
        onKeyDown={(e) => onArrows(e, back)}>
        {items.map((it, i) => it.label === "-" ? <hr key={i} /> : (
          <button key={i} role="menuitem" className={(it.danger ? "danger " : "") + (open?.i === i ? "on" : "")} disabled={it.disabled}
            title={it.disabled ? it.why : undefined} aria-haspopup={it.sub ? "menu" : undefined} aria-expanded={it.sub ? open?.i === i : undefined}
            onMouseEnter={(e) => (it.sub ? openSub(i, e.currentTarget) : setOpen(null))}
            onKeyDown={(e) => { if (it.sub && (e.key === "ArrowRight" || e.key === "Enter")) { e.preventDefault(); openSub(i, e.currentTarget) } }}
            onClick={(e) => { if (it.sub) openSub(i, e.currentTarget); else { it.run?.(); onClose() } }}>
            <span>{it.label}</span>
            {it.sub ? <i aria-hidden>›</i> : it.hint && <kbd>{it.hint}</kbd>}
          </button>
        ))}
      </div>
      {open && items[open.i]?.sub && (
        <Panel key={open.i} items={items[open.i].sub!} x={open.x} y={open.y} onClose={onClose} label={items[open.i].label}
          back={() => { setOpen(null); ref.current?.querySelectorAll<HTMLButtonElement>(":scope > button")[open.i]?.focus() }} />
      )}
    </>
  )
}

/**
 * Right-click menu for a box: Edit, Duplicate, Connect to…, Move to…, Delete.
 * Connect and Move only list what the schema allows, so every choice is valid.
 */
export function ContextMenu({ at, onClose }: { at: MenuAt; onClose: () => void }) {
  const { diagram, duplicate, remove, connect, moveTo, edit, setGroup, view } = useDiagram()
  const { schema, byType } = useSchema()

  useEffect(() => {
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent) {
        if (e.key !== "Escape") return
        e.stopImmediatePropagation() // Esc closes only the menu, not the inspector too
        onClose()
      } else if (!(e.target as HTMLElement).closest(".rx-menu")) onClose()
    }
    window.addEventListener("keydown", close, true)
    window.addEventListener("pointerdown", close, true)
    window.addEventListener("resize", onClose)
    return () => {
      window.removeEventListener("keydown", close, true)
      window.removeEventListener("pointerdown", close, true)
      window.removeEventListener("resize", onClose)
    }
  }, [onClose])

  const conn = useDiagramConnection()
  const r = diagram?.resources.find((x) => x.id === at.id)
  if (!diagram || !r) return null
  const name = (id: string) => diagram.resources.find((x) => x.id === id)?.name ?? id
  const typeLabel = (id: string) => {
    const t = diagram.resources.find((x) => x.id === id)?.type
    return t ? byType[t]?.label.toLowerCase() ?? t : ""
  }
  const container = byType[r.type]?.container
  const inside = descendants(diagram, r.id).length
  const noSchema = "Needs rubixd running"

  const conns = schema ? connectOptions(diagram, r.id, schema) : []
  const routeAll = routeAllOptions(diagram, r.id)
  const moves = schema ? moveOptions(diagram, r.id, schema) : []

  // The group it's in now isn't offered; a box in a network can follow it again.
  const group = resourceGroupOf(diagram, r.id), network = inheritedGroup(diagram, r)
  const groupItems: Item[] = !hasGroup(r.type) ? [] : [
    ...(r.container_id && group !== network ? [{ label: `Same as its network (${name(network)})`, run: () => setGroup([r.id], "") }] : []),
    ...groups(diagram).filter((g) => g.id !== group && !(r.container_id && g.id === network)).map((g) => ({ label: g.name, run: () => setGroup([r.id], g.id) })),
  ]

  const vm = r.type === "compute.virtual_machine"
  const items: Item[] = [
    { label: "Edit…", run: () => editBox(r.id) },
    ...(vm ? [{
      label: "Open terminal", disabled: !conn || !schema,
      why: !schema ? noSchema : "Choose where this diagram deploys first",
      run: () => { if (conn) void useTerminal.getState().open(r.id, conn.id) },
    }] : []),
    ...(canEnd(r) ? [{ label: "Check connectivity…", run: () => useConnectivity.getState().start(r.id) }] : []),
    { label: "Duplicate", hint: `${MOD}D`, disabled: container, why: "Networks and groups can't be duplicated yet", run: () => duplicate(r.id) },
    { label: "-" },
    ...(view === "groups" ? [] : [{
      label: "Connect to", disabled: !conns.length && !routeAll.length, why: schema ? "Nothing this can connect to" : noSchema,
      // "Protected by nsg-web" when this box starts the connection;
      // "snet-web · protected by this" when the other box does.
      // A route table also offers "Send all traffic to afw-hub", which writes the route.
      sub: [
        ...conns.map((c) => ({
          label: c.source === r.id ? `${c.label[0].toUpperCase()}${c.label.slice(1)} ${name(c.other)}` : `${name(c.other)} · ${c.label} this`,
          run: () => connect(c.source, c.target, c.relationship),
        })),
        ...routeAll.map((fw) => ({
          label: `Send all traffic (0.0.0.0/0) to ${fw.name}`,
          run: () => edit(`Route ${r.name} through ${fw.name}`, (d) => routeAllTo(d, r.id, fw.id)),
        })),
      ],
    },
    {
      label: "Move to", disabled: !moves.length, why: schema ? "No other place this can go" : noSchema,
      sub: moves.map((c) => ({ label: `${c.name} · ${typeLabel(c.id)}`, run: () => moveTo(r.id, c.id) })),
    }]),
    ...(hasGroup(r.type) ? [{ label: "Resource group", disabled: !groupItems.length, why: "This diagram has only one resource group", sub: groupItems }] : []),
    { label: "-" },
    { label: inside ? `Delete with ${inside} inside` : "Delete", hint: "⌫", danger: true, run: () => remove(r.id) },
  ]

  return <Panel items={items} x={at.x} y={at.y} onClose={onClose} label={`Actions for ${r.name}`} />
}
