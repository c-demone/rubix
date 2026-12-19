import { useState } from "react"
import { linesToRequired, linesToTags, requiredToLines, tagsToLines } from "../../lib/tags"
import { useDiagram } from "../../state/diagram"

/** Settings › Tags: the open diagram's tags and the tags it requires. Saved to the .rbx as one undoable edit. */
export function TagsTab() {
  const meta = useDiagram((s) => s.diagram?.metadata)
  if (!meta) return <p className="dim">Open a diagram to set its tags.</p>
  return <TagsForm key={JSON.stringify([meta.tags ?? {}, meta.required_tags ?? []])} tags={meta.tags} required={meta.required_tags} />
}

function TagsForm({ tags, required }: { tags?: Record<string, string>; required?: { name: string; values?: string[] }[] }) {
  const [t, setT] = useState(tagsToLines(tags).join("\n"))
  const [r, setR] = useState(requiredToLines(required).join("\n"))
  const lines = (s: string) => s.split("\n").map((x) => x.trim()).filter(Boolean)
  const nextTags = linesToTags(lines(t))
  const nextReq = linesToRequired(lines(r))
  const changed = JSON.stringify([nextTags ?? {}, nextReq ?? []]) !== JSON.stringify([tags ?? {}, required ?? []])
  const save = () => useDiagram.getState().edit("Change the diagram's tags",
    (d) => ({ ...d, metadata: { ...d.metadata, tags: nextTags, required_tags: nextReq } }))
  return (
    <>
      <h3>This diagram's tags</h3>
      <p className="dim">On everything it deploys that takes tags, with <code>ManagedBy</code> and <code>Diagram</code>. A resource group's tags (inspector › Advanced) go on everything in it, and a resource's own win.</p>
      <label className="rx-field">Name = value, one per line
        <textarea rows={4} className="mono" value={t} onChange={(e) => setT(e.target.value)} placeholder={"CostCenter = 1234\nOwner = hpc-team"} spellCheck={false} />
      </label>

      <h3>Required tags</h3>
      <p className="dim">Review shows an error, which blocks Deploy, for a resource group without them, with a Fix when allowed values are listed (it adds the first). List values after a colon.</p>
      <label className="rx-field">One per line
        <textarea rows={3} className="mono" value={r} onChange={(e) => setR(e.target.value)} placeholder={"CostCenter\nEnvironment: dev, test, prod"} spellCheck={false} />
      </label>
      <button className="rx-btn" disabled={!changed} onClick={save}>Save to diagram</button>
    </>
  )
}
