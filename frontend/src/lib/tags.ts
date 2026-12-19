/** Tags as "Name = value" lines, for the inspector and Settings › Tags. */
export function tagsToLines(tags?: Record<string, string>): string[] {
  return Object.entries(tags ?? {}).sort(([a], [b]) => a.localeCompare(b)).map(([k, v]) => `${k} = ${v}`)
}

/** Lines back to tags; a line without "=" is a tag with an empty value. */
export function linesToTags(lines: string[]): Record<string, string> | undefined {
  const out: Record<string, string> = {}
  for (const l of lines) {
    const i = l.indexOf("=")
    const k = (i < 0 ? l : l.slice(0, i)).trim()
    if (k) out[k] = i < 0 ? "" : l.slice(i + 1).trim()
  }
  return Object.keys(out).length ? out : undefined
}

export interface RequiredTag { name: string; values?: string[] }

/** "Name" or "Name: a, b, c" (allowed values; the first is what Fix sets). */
export function requiredToLines(req?: RequiredTag[]): string[] {
  return (req ?? []).map((r) => (r.values?.length ? `${r.name}: ${r.values.join(", ")}` : r.name))
}

export function linesToRequired(lines: string[]): RequiredTag[] | undefined {
  const out: RequiredTag[] = []
  for (const l of lines) {
    const i = l.indexOf(":")
    const name = (i < 0 ? l : l.slice(0, i)).trim()
    if (!name) continue
    const values = i < 0 ? [] : l.slice(i + 1).split(",").map((v) => v.trim()).filter(Boolean)
    out.push(values.length ? { name, values } : { name })
  }
  return out.length ? out : undefined
}
