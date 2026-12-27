import { useState } from "react"
import { getBackend, getDefaultSshKey } from "../../lib/api"
import { isSshPublicKey, keyLabel } from "../../lib/sshKey"
import "../panels.css"

/**
 * SSH public key editor with a button that reads ~/.ssh/*.pub through the
 * backend. Only valid keys (or an empty value) are passed to onChange.
 */
export function SshKeyField({ value, onChange, id }: { value: string; onChange: (key: string) => void; id?: string }) {
  const [draft, setDraft] = useState(value)
  const [note, setNote] = useState<{ kind: "ok" | "err"; text: string }>()

  const valid = draft.trim() === "" || isSshPublicKey(draft)
  function commit(v: string) {
    setDraft(v)
    if (v.trim() === "" || isSshPublicKey(v)) onChange(v)
  }

  async function loadDefault() {
    try {
      const { path, key } = await getDefaultSshKey(await getBackend())
      commit(key)
      setNote({ kind: "ok", text: `Loaded ${path}` })
    } catch (e) {
      setNote({ kind: "err", text: e instanceof Error ? e.message : String(e) })
    }
  }

  return (
    <>
      <label className="rx-field">SSH public key
        <textarea id={id} className="rx-key" rows={3} spellCheck={false} value={draft} placeholder="ssh-ed25519 AAAA… you@host"
          onChange={(e) => commit(e.target.value)} aria-invalid={!valid} />
      </label>
      <div className="rx-key__row">
        <button className="rx-btn" type="button" onClick={loadDefault}>Use ~/.ssh key</button>
        {!valid && <span className="rx-err">Not an OpenSSH public key. Paste the contents of a .pub file, never the private key.</span>}
        {valid && note && <span className={note.kind === "ok" ? "rx-ok" : "rx-warn"}>{note.text}</span>}
        {valid && !note && value && <span className="dim">{keyLabel(value)}</span>}
      </div>
      <p className="dim">Used for Linux VMs whose diagram has no key of its own. Passed to the deploy as TF_VAR_admin_ssh_public_key; only the public key is ever read.</p>
    </>
  )
}
