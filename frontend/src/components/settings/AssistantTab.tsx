import { useEffect, useState } from "react"
import { deleteAssistantKey, getAssistantProviders, getBackend, setAssistantKey, type AssistantProviderInfo } from "../../lib/api"
import { pruneOldChats, useAssistant } from "../../state/assistant"
import { useSettings, type LlmProvider } from "../../state/settings"

/**
 * Settings › Assistant: which model the assistant uses, and its key. Keys
 * go to rubixd, which keeps them in the OS keychain and never sends them
 * back; only the provider, model and a local model's address are kept here.
 */
export function AssistantTab() {
  const { llm, setLlm } = useSettings()
  const [providers, setProviders] = useState<AssistantProviderInfo[]>([])
  const [key, setKey] = useState("")
  const [msg, setMsg] = useState("")
  const [error, setError] = useState("")

  const [tick, setTick] = useState(0)
  const load = () => setTick((t) => t + 1)
  useEffect(() => {
    let live = true
    getBackend().then(getAssistantProviders)
      .then((p) => { if (live) setProviders(p) })
      .catch((e: Error) => { if (live) setError(e.message) })
    return () => { live = false }
  }, [tick])

  const p = providers.find((x) => x.id === llm.provider)
  const pick = (id: string) => { setLlm({ provider: id as LlmProvider, model: "", baseUrl: "" }); setKey(""); setMsg("") }

  async function saveKey() {
    if (!p || !key.trim()) return
    try {
      await setAssistantKey(await getBackend(), p.id, key.trim())
      setKey(""); setMsg("Saved in your keychain."); load()
    } catch (e) { setError((e as Error).message) }
  }
  async function removeKey() {
    if (!p) return
    try { await deleteAssistantKey(await getBackend(), p.id); setMsg("Removed."); load() } catch (e) { setError((e as Error).message) }
  }

  return (<>
    <h3>Model</h3>
    <p className="dim">The assistant works through Rubix's own checks, and it proposes changes you accept or reject. It never sees your cloud
      sign-in or subscription IDs, and it can't plan or deploy. What you type and the open diagram's design go to the provider you pick.</p>
    <label className="rx-radio">
      <input type="radio" name="llm" checked={llm.provider === "none"} onChange={() => pick("none")} />
      <span><b>Off</b></span>
    </label>
    {providers.map((x) => (
      <label key={x.id} className="rx-radio">
        <input type="radio" name="llm" checked={llm.provider === x.id} onChange={() => pick(x.id)} />
        <span><b>{x.name}</b><small>{x.has_key ? "Key saved" : x.needs_key ? x.key_help : "Runs on your machine: nothing leaves it"}</small></span>
      </label>
    ))}
    {p && (<>
      <label className="rx-field">Model
        <input value={llm.model} onChange={(e) => setLlm({ model: e.target.value })} placeholder={p.default_model} spellCheck={false} />
      </label>
      {p.base_url_editable && (
        <label className="rx-field">Address
          <input value={llm.baseUrl} onChange={(e) => setLlm({ baseUrl: e.target.value })} placeholder={p.base_url} spellCheck={false} />
        </label>
      )}
      <label className="rx-field">{p.id === "copilot" ? "GitHub token" : "API key"}{!p.needs_key && " (optional)"}
        <input type="password" value={key} onChange={(e) => setKey(e.target.value)} autoComplete="off"
          placeholder={p.has_key ? "•••••••• saved; paste a new one to replace it" : p.key_help} />
      </label>
      <div className="rx-row">
        <button className="rx-btn" disabled={!key.trim()} onClick={() => void saveKey()}>Save key</button>
        {p.has_key && <button className="rx-btn" onClick={() => void removeKey()}>Remove key</button>}
        {msg && <span className="dim">{msg}</span>}
      </div>
      <p className="dim">Your provider bills you for what the chat uses; the panel shows the tokens.</p>
    </>)}
    <ChatHistorySettings />
    {error && <p className="rx-err" role="alert">{error}</p>}
  </>)
}

/** How long chats stay on this computer, and deleting them all. */
function ChatHistorySettings() {
  const { keepChatDays, setKeepChatDays } = useSettings()
  const [days, setDays] = useState(String(keepChatDays))
  const [asking, setAsking] = useState(false)
  const [note, setNote] = useState("")

  // Applied when they leave the field, not while typing: "3" on the way to "30" would delete chats.
  async function apply() {
    const before = keepChatDays
    setKeepChatDays(Number(days))
    const now = useSettings.getState().keepChatDays
    setDays(String(now))
    if (now === before) return
    if (now === 0) return setNote("New chats aren't saved. Ones already saved stay until you delete them.")
    try {
      const n = await pruneOldChats()
      setNote(n ? `Saved. ${n} older ${n === 1 ? "chat was" : "chats were"} deleted.` : "Saved.")
    } catch (e) { setNote((e as Error).message) }
  }
  async function removeAll() {
    setAsking(false)
    try { await useAssistant.getState().removeAll(); setNote("All chats deleted.") } catch (e) { setNote((e as Error).message) }
  }

  return (<>
    <h3>Chat history</h3>
    <label className="rx-field-inline">Keep chats for
      <input type="number" min={0} max={3650} value={days} aria-label="Days to keep chat history"
        onChange={(e) => setDays(e.target.value)} onBlur={() => void apply()} onKeyDown={(e) => { if (e.key === "Enter") e.currentTarget.blur() }} />
      days
    </label>
    <p className="dim">Counted from a chat's last message. Each diagram keeps its own chats, on this computer only and without your API keys. 0 saves none.</p>
    <div className="rx-row">
      {asking ? (<>
        <span>Delete every diagram's chats? This can't be undone.</span>
        <button className="rx-btn destroy" onClick={() => void removeAll()}>Delete all</button>
        <button className="rx-btn" autoFocus onClick={() => setAsking(false)}>Cancel</button>
      </>) : <button className="rx-btn" onClick={() => setAsking(true)}>Delete all chats…</button>}
      {note && <span className="dim" role="status">{note}</span>}
    </div>
  </>)
}
