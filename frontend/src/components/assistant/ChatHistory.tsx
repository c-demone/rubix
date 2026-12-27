import { useEffect, useRef, useState } from "react"
import { chatWhen } from "../../lib/assistant"
import { useAssistant } from "../../state/assistant"

/** The clock in the Assistant's header: this diagram's earlier chats, to reopen or delete. */
export function ChatHistory() {
  const { chats, chatId, openChat, removeChat } = useAssistant()
  const [open, setOpen] = useState(false)
  const [asking, setAsking] = useState<string>()
  const root = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !root.current?.contains(e.target as Node)) { setOpen(false); setAsking(undefined) }
    }
    window.addEventListener("pointerdown", close)
    window.addEventListener("keydown", close)
    return () => { window.removeEventListener("pointerdown", close); window.removeEventListener("keydown", close) }
  }, [open])

  if (!chats.length) return null
  return (
    <div className="rx-chats" ref={root}>
      <button className="rx-chats__btn" aria-expanded={open} aria-label="Earlier chats" title="Earlier chats about this diagram" onClick={() => setOpen(!open)}>
        <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden><path d="M4.5 12a7.5 7.5 0 1 0 2.4-5.5L4.5 8.7M4.5 4.5v4.2h4.2M12 8v4.3l2.8 1.7" /></svg>
      </button>
      {open && (
        <div className="rx-chats__list" role="group" aria-label="Earlier chats">
          <ul>
            {chats.map((c) => (
              <li key={c.id} className={c.id === chatId ? "on" : undefined}>
                <button className="open" aria-current={c.id === chatId || undefined} onClick={() => { setOpen(false); void openChat(c.id) }}>
                  <span>{c.title || "Untitled chat"}</span><small>{chatWhen(c.updated)}</small>
                </button>
                {asking === c.id
                  ? <button className="del sure" autoFocus onClick={() => { setAsking(undefined); void removeChat(c.id) }}>Delete</button>
                  : <button className="del" aria-label={`Delete ${c.title}`} title="Delete this chat" onClick={() => setAsking(c.id)}>✕</button>}
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}
