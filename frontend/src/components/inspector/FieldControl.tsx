import { linesToTags, tagsToLines } from "../../lib/tags"
import { useState } from "react"
import { SizePicker } from "./SizePicker"
import type { FieldSpec } from "../../lib/api"
import { humanize } from "../../lib/messages"
import { isSshPublicKey } from "../../lib/sshKey"
import { RulesEditor } from "./RulesEditor"
import { RoutesEditor } from "./RoutesEditor"
import { FirewallRulesEditor } from "./FirewallRulesEditor"
import { LiveField } from "./LiveField"

export interface FieldProps {
  spec: FieldSpec
  value: unknown
  /** Writes the new value; `group` merges rapid changes into one undo step. */
  onChange: (value: unknown, group?: boolean) => void
  /** Messages from validation, keyed by sub-path for rules ("[0].to_port"). */
  errors: Map<string, string[]>
  /** ssh_key value meaning "use the connection's key". */
  sshFromConnection: string
  /** Azure Firewalls in the diagram, for routes that name one. */
  firewalls?: { id: string; name: string }[]
  /** The resource's region (or the diagram's), for fields Azure supplies choices for. */
  region?: string
  /** For a VM size: the scale set runs as Spot, so only Spot sizes are offered. */
  spot?: boolean
  /** For a "ref" field: the resources it can point at, and how to make a new one. */
  refs?: { id: string; name: string }[]
  onNewRef?: () => void
  /** What a new one is called in the list ("key vault"). */
  refLabel?: string
}

/** The "make a new one" choice in a ref field's list. */
const NEW = "\u0000new"

const str = (v: unknown) => (v === undefined || v === null ? "" : String(v))

/**
 * A text box that edits a list as comma-separated text. It keeps the user's
 * typing (including a trailing comma) while focused and commits on every
 * change, so the canvas and validation stay live.
 */
function ListInput({ id, value, onChange, placeholder, mono, invalid }: {
  id: string; value: string[]; onChange: (v: string[]) => void; placeholder?: string; mono?: boolean; invalid?: boolean
}) {
  const [draft, setDraft] = useState<string | null>(null)
  const shown = draft ?? value.join(", ")
  return (
    <input id={id} className={mono ? "mono" : undefined} value={shown} placeholder={placeholder} aria-invalid={invalid} spellCheck={false}
      onFocus={() => setDraft(value.join(", "))} onBlur={() => setDraft(null)}
      onChange={(e) => {
        setDraft(e.target.value)
        onChange(e.target.value.split(/[,\s]+/).map((x) => x.trim()).filter(Boolean))
      }} />
  )
}

/**
 * Several strings, one per line (a custom role's permissions). Like
 * ListInput, the text is kept while typing so a new empty line survives.
 */
function LinesInput({ id, value, onChange, placeholder, invalid }: {
  id: string; value: string[]; onChange: (v: string[]) => void; placeholder?: string; invalid?: boolean
}) {
  const [draft, setDraft] = useState<string | null>(null)
  const shown = draft ?? value.join("\n")
  return (
    <textarea id={id} rows={Math.min(10, Math.max(2, value.length * 2 + 1))} className="mono" value={shown} placeholder={placeholder}
      aria-invalid={invalid} spellCheck={false}
      onFocus={() => setDraft(value.join("\n"))} onBlur={() => setDraft(null)}
      onChange={(e) => {
        setDraft(e.target.value)
        onChange(e.target.value.split("\n").map((x) => x.trim()).filter(Boolean))
      }} />
  )
}

/** One field of the inspector form, drawn according to its kind. */
export function FieldControl({ spec, value, onChange, errors, sshFromConnection, firewalls = [], region = "", spot = false, refs = [], onNewRef, refLabel = "resource" }: FieldProps) {
  const own = errors.get("") ?? []
  const invalid = own.length > 0
  const id = `rx-f-${spec.path}`

  let control: React.ReactNode
  switch (spec.kind === "vmsize" ? "vmsize" : spec.live ? "live" : spec.kind) {
    case "vmsize":
      control = <SizePicker id={id} value={str(value)} region={region} spot={spot} invalid={invalid} onChange={(v) => onChange(v)} />
      break
    case "live":
      control = <LiveField spec={spec} id={id} value={str(value)} region={region} invalid={invalid} onChange={onChange} />
      break
    case "bool":
      return (
        <label className="rx-insp__check">
          <input type="checkbox" checked={value === true} onChange={(e) => onChange(e.target.checked)} />
          <span><b>{spec.label}</b>{spec.help && <small>{spec.help}</small>}</span>
          {own.map((m) => <em key={m} className="rx-err">{humanize(m)}</em>)}
        </label>
      )
    case "rules":
      return (
        <div className="rx-insp__field">
          <span className="rx-insp__label">{spec.label}</span>
          <RulesEditor dir={spec.path.endsWith("egress") ? "out" : "in"} value={(value as never[]) ?? []} onChange={onChange} errors={errors} />
          {spec.help && <small className="dim">{spec.help}</small>}
        </div>
      )
    case "routes":
      return (
        <div className="rx-insp__field">
          <span className="rx-insp__label">{spec.label}</span>
          <RoutesEditor value={(value as never[]) ?? []} onChange={onChange} errors={errors} firewalls={firewalls} />
          {spec.help && <small className="dim">{spec.help}</small>}
        </div>
      )
    case "fwrules":
      return (
        <div className="rx-insp__field">
          <span className="rx-insp__label">{spec.label}</span>
          <FirewallRulesEditor value={(value as never[]) ?? []} onChange={onChange} errors={errors} />
          {spec.help && <small className="dim">{spec.help}</small>}
        </div>
      )
    case "enum": {
      const v = str(value)
      const opts = spec.options ?? []
      const unknown = v && !opts.some((o) => o.value === v)
      control = (
        <select id={id} value={v} aria-invalid={invalid} onChange={(e) => onChange(e.target.value)}>
          {(!spec.required || !v) && <option value="">{spec.required ? "Choose…" : spec.placeholder ?? "Default"}</option>}
          {unknown && <option value={v}>{v}</option>}
          {opts.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
        </select>
      )
      break
    }
    case "ref": {
      const v = str(value)
      control = (
        <select id={id} value={v} aria-invalid={invalid}
          onChange={(e) => (e.target.value === NEW ? onNewRef?.() : onChange(e.target.value))}>
          <option value="">{spec.required && !v ? "Choose…" : spec.placeholder ?? "None"}</option>
          {v && !refs.some((x) => x.id === v) && <option value={v}>(missing)</option>}
          {refs.map((x) => <option key={x.id} value={x.id}>{x.name}</option>)}
          {onNewRef && <option value={NEW}>New {refLabel}</option>}
        </select>
      )
      break
    }
    case "number":
      control = (
        <input id={id} type="number" inputMode="numeric" value={str(value)} min={spec.min} max={spec.max} step={spec.step} placeholder={spec.placeholder}
          aria-invalid={invalid} onChange={(e) => onChange(e.target.value === "" ? undefined : Number(e.target.value), true)} />
      )
      break
    case "textarea":
      control = (
        <textarea id={id} rows={4} className="mono" value={str(value)} placeholder={spec.placeholder} spellCheck={false}
          aria-invalid={invalid} onChange={(e) => onChange(e.target.value, true)} />
      )
      break
    case "tags":
      control = <LinesInput id={id} value={tagsToLines(value as Record<string, string> | undefined)} placeholder={spec.placeholder}
        invalid={invalid} onChange={(v) => onChange(linesToTags(v), true)} />
      break
    case "lines":
      control = <LinesInput id={id} value={(value as string[] | undefined) ?? []} placeholder={spec.placeholder}
        invalid={invalid || [...errors.keys()].some((k) => k.startsWith("["))} onChange={(v) => onChange(v, true)} />
      break
    case "cidrlist":
    case "list":
      if (spec.kind === "list" && spec.options?.length) {
        const set = new Set((value as string[] | undefined) ?? [])
        control = (
          <span className="rx-insp__chips">
            {spec.options.map((o) => (
              <label key={o.value} className={"rx-insp__chip" + (set.has(o.value) ? " on" : "")}>
                <input type="checkbox" checked={set.has(o.value)} onChange={(e) => {
                  const next = new Set(set)
                  if (e.target.checked) next.add(o.value)
                  else next.delete(o.value)
                  onChange(spec.options!.map((x) => x.value).filter((x) => next.has(x)))
                }} />{o.label}
              </label>
            ))}
          </span>
        )
      } else {
        control = <ListInput id={id} value={(value as string[] | undefined) ?? []} placeholder={spec.placeholder ?? "comma separated"}
          mono invalid={invalid || [...errors.keys()].some((k) => k.startsWith("["))} onChange={(v) => onChange(v, true)} />
      }
      break
    case "sshkey": {
      const v = str(value)
      const fromConn = v === "" || v === sshFromConnection || !isSshPublicKey(v)
      control = (
        <>
          <select id={id} value={fromConn ? "conn" : "custom"}
            onChange={(e) => onChange(e.target.value === "conn" ? sshFromConnection : "")}>
            <option value="conn">The connection's key</option>
            <option value="custom">A key for this VM only…</option>
          </select>
          {!fromConn || (v !== sshFromConnection && v !== "") ? (
            <textarea rows={3} className="mono" value={v === sshFromConnection ? "" : v} placeholder="ssh-ed25519 AAAA… you@host"
              spellCheck={false} aria-invalid={v !== "" && !isSshPublicKey(v)} onChange={(e) => onChange(e.target.value.trim(), true)} />
          ) : null}
        </>
      )
      break
    }
    default: // text, cidr
      control = (
        <input id={id} className={spec.kind === "cidr" ? "mono" : undefined} value={str(value)} placeholder={spec.placeholder}
          spellCheck={false} aria-invalid={invalid} onChange={(e) => onChange(e.target.value, true)} />
      )
  }

  const sub = [...errors.entries()].filter(([k]) => k !== "").flatMap(([, m]) => m)
  return (
    <div className="rx-insp__field">
      <label className="rx-insp__label" htmlFor={id}>{spec.label}{spec.required && <i aria-label="required">*</i>}</label>
      {control}
      {[...own, ...sub].map((m) => <span key={m} className="rx-err">{humanize(m)}</span>)}
      {spec.help && <small className="dim">{spec.help}</small>}
    </div>
  )
}
