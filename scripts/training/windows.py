"""What the browser can't show: a text editor, a terminal and the computer's own file dialog, drawn over the app.

Their contents are real: files from the repo, and what the commands print when they're run.
"""
from pathlib import Path

CSS = r"""
  .tw{position:fixed;z-index:2147482000;left:50%;top:84px;translate:-50% 0;width:1060px;border-radius:12px;background:#0d1117;overflow:hidden;
    border:1px solid #39424f;box-shadow:0 24px 70px rgba(0,0,0,.65);font:16px/1.6 Inter,sans-serif;color:#e6edf3;animation:tw .25s ease-out}
  @keyframes tw{from{opacity:0;transform:translateY(8px)}}
  .tw header{padding:9px 14px;background:#1b222c;color:#c3ccd8;font:600 13px Inter,sans-serif}
  .tw pre{margin:0;padding:14px 18px;min-height:var(--tall,0);font:var(--size,17px)/1.6 "JetBrains Mono",monospace;white-space:pre-wrap;overflow-wrap:anywhere}
  .tw .k{color:#4da3ff}.tw .c{color:#8b97a7}.tw .no{color:#ff8a8a}.tw .ok{color:#6ee7a0}
  .tw.term{top:150px}.tw.term header::before{content:"›_ ";color:#6ee7a0}
  .tw.pick{width:640px;top:150px;z-index:2147482100;background:#20262f}
  .tw.pick ul{list-style:none;margin:0;padding:8px}.tw.pick li{display:flex;gap:12px;padding:8px 12px;border-radius:7px}
  .tw.pick li i{font-style:normal;margin-left:auto;color:#9aa6b5}.tw.pick li.off{opacity:.38}.tw.pick li.on{background:#0078d4}.tw.pick li.on i{color:#fff}
  .tw.pick footer{display:flex;justify-content:flex-end;gap:8px;padding:10px 14px;border-top:1px solid #39424f}
  .tw.pick button{font:600 13px Inter,sans-serif;padding:7px 18px;border-radius:7px;border:1px solid #4a5563;background:#2c343f;color:#e6edf3}
  .tw.pick button.go{background:#0078d4;border-color:#0078d4}
"""
JS = r"""([what, a]) => {
  if (!document.querySelector('#tw-css')) document.head.appendChild(Object.assign(document.createElement('style'), {id: 'tw-css', textContent: a.css}))
  const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;')
  const line = (l, lang) => lang === 'go'
    ? esc(l).replace(/(\/\/.*)$/, '<span class="c">$1</span>').replace(/\b(func|return|if|err|nil|package|var|for|range)\b(?![^<]*<\/span>)/g, '<span class="k">$1</span>')
    : esc(l).replace(/^( *-? *)([a-z_]+:)/, '$1<span class="k">$2</span>')
  const make = (cls) => { document.querySelectorAll('.tw.' + cls).forEach((x) => x.remove()); return document.body.appendChild(Object.assign(document.createElement('div'), {className: 'tw ' + cls})) }
  if (what === 'close') document.querySelectorAll('.tw').forEach((x) => x.remove())
  if (what === 'editor' || what === 'term') {
    const t = make(what); t.innerHTML = '<header></header><pre></pre>'; t.firstChild.textContent = a.title
    if (a.tall) t.style.setProperty('--tall', a.tall + 'px'); if (a.size) t.style.setProperty('--size', a.size + 'px')
  }
  if (what === 'text') document.querySelector('.tw.editor pre').innerHTML = a.text.split('\n').map((l, i) => `<div class="l" data-l="${i + 1}">${line(l, a.lang) || ' '}</div>`).join('')
  if (what === 'out') document.querySelector('.tw.term pre').innerHTML = a.lines.map(([c, l]) => `<div class="${c}">${esc(l) || ' '}</div>`).join('')
  if (what === 'pick') {
    const t = make('pick')
    t.innerHTML = '<header></header><ul></ul><footer><button>Cancel</button><button class="go">Open</button></footer>'
    t.firstChild.textContent = a.folder
    for (const [name, kind, ok] of a.files) { const li = document.createElement('li'); li.className = ok ? '' : 'off'; li.innerHTML = `<span>${esc(name)}</span><i>${esc(kind)}</i>`; t.children[1].append(li) }
  }
  if (what === 'chosen') document.querySelectorAll('.tw.pick li').forEach((li) => li.classList.toggle('on', li.firstChild.textContent === a.name))
}"""
KINDS = {".yaml": ("Rule file", True), ".rbx": ("Rubix diagram", False), ".docx": ("Document", False), ".pdf": ("Document", False)}


class Windows:
    """For a Director: self.page, pause, point and click."""

    async def _draw(self, what: str, **a) -> None:
        await self.page.evaluate(JS, [what, {"css": CSS, **a}])

    async def close_windows(self) -> None:
        await self._draw("close")

    # A text editor
    async def editor(self, title: str, text: str = "", lang: str = "yaml", tall: int = 0, size: int = 17) -> None:
        self.text, self.lang = text, lang
        await self._draw("editor", title=title, tall=tall, size=size)
        await self._draw("text", text=text, lang=lang)

    async def write(self, more: str, seconds: float) -> None:
        """Types into the editor, taking about this long."""
        steps = max(1, int(seconds / 0.06))
        for i in range(1, steps + 1):
            await self._draw("text", text=self.text + more[:round(len(more) * i / steps)], lang=self.lang)
            await self.pause(seconds / steps)
        self.text += more

    async def lines(self, first: int, last: int) -> dict:
        """Where these lines of the editor are, to ring them."""
        a = await self.page.locator(f".tw.editor .l[data-l='{first}']").bounding_box()
        b = await self.page.locator(f".tw.editor .l[data-l='{last}']").bounding_box()
        return {"x": a["x"], "y": a["y"] + 5, "width": a["width"], "height": b["y"] + b["height"] - a["y"] - 6}

    async def words(self, text: str) -> dict:
        """Where these words of the editor are, to ring them."""
        return await self.page.evaluate("""text => {
          for (const l of document.querySelectorAll('.tw.editor .l')) for (const n of [l, ...l.childNodes]) {
            if (n.nodeType !== 3 || !n.data.includes(text)) continue
            const r = document.createRange(), at = n.data.indexOf(text); r.setStart(n, at); r.setEnd(n, at + text.length)
            const {x, y, width, height} = r.getBoundingClientRect(); return {x, y: y + 5, width, height: height - 6}
          }
        }""", text)

    # A terminal
    async def terminal(self, title: str = "Terminal", tall: int = 210) -> None:
        self.shown = []
        await self._draw("term", title=title, tall=tall)

    async def run(self, command: str, output: str = "", seconds: float = 1.6) -> None:
        """Types a command, then prints what it said."""
        steps = max(1, int(seconds / 0.06))
        for i in range(1, steps + 1):
            await self._draw("out", lines=[*self.shown, ("", "$ " + command[:round(len(command) * i / steps)])])
            await self.pause(seconds / steps)
        self.shown.append(("", "$ " + command))
        await self.pause(0.35)
        for out in output.strip().splitlines():
            self.shown.append(("no" if ": error " in out else "ok" if out.startswith("ok") else "c", out))
        await self._draw("out", lines=self.shown)

    # The computer's file dialog. The real one belongs to macOS or Windows, so a film of the page can't show it.
    async def pick(self, button, file: Path, also: list[str], folder: str = "rubix-rules", name: str | None = None, look: float = 0.9) -> None:
        """Clicks a button that asks for a file, and picks one. Files Rubix doesn't take are greyed out, as they are in the real dialog."""
        name = name or file.name
        async with self.page.expect_file_chooser() as chooser:
            await button.click()
        files = [(n, *KINDS[Path(n).suffix]) for n in sorted([name, *also])]
        await self._draw("pick", folder=folder, files=files)
        await self.pause(look)
        await self.point(self.page.locator(".tw.pick li", has_text=name), 0.6)
        await self._draw("chosen", name=name)
        await self.pause(0.6)
        await self.point(self.page.locator(".tw.pick .go"), 0.5)
        await self.pause(0.3)
        await self.page.evaluate("document.querySelector('.tw.pick').remove()")
        await (await chooser.value).set_files({"name": name, "mimeType": "text/yaml", "buffer": file.read_bytes()})
