// SPDX-License-Identifier: AGPL-3.0-only
// The look of the Rubix test plan. The booklet layout is the one the LUX test plan uses
// (same maker, same series); the colours, type and mark are Rubix's own, from
// docs/design-system.md: Azure blue for what moves, ink and slate for structure,
// pale blue-grey tiles, Inter for reading, Space Grotesk for display, JetBrains Mono for code.

#let ink = rgb("#111827")
#let body-text = rgb("#2a3548")
#let slate = rgb("#56657a")
#let paper = rgb("#eef3f9")
#let canvas = rgb("#e4e8f0")
#let border = rgb("#d0d8e4")
#let rule = rgb("#c3ccd9")
#let azure = rgb("#0078d4")
#let azure-text = rgb("#0067b8")
#let azure-pale = rgb("#e1effb")
#let success = rgb("#0a8f4e")
#let warn = rgb("#9a6b00")
#let violet = rgb("#5b35d5")
#let error = rgb("#c23b3e")

/// The print edition: page count a multiple of four (notes pages before the back cover),
/// nothing printed to the page edge. The screen edition skips the notes pages.
#let print-mode = sys.inputs.at("print", default: "1") == "1"

#let product = [Rubix]
#let doc-title = [Test plan]
#let sans = ("Inter", "JetBrains Mono")
#let display = ("Space Grotesk", "Inter", "JetBrains Mono")

#let ico(name, size: 14pt) = box(baseline: 18%, image("figures/icons/" + name + ".svg", width: size))

// ── Status chips ────────────────────────────────────────────────────────────
// State is never colour alone: each chip pairs a mark or a word with its colour.
#let chip(mark, label, fg, fill) = box(
  inset: (x: 5pt, y: 2.6pt), outset: (y: 1pt), radius: 8pt, fill: fill,
  {
    if mark != none { box(baseline: 15%, image("figures/icons/" + mark + ".svg", width: 7.5pt)); h(3pt) }
    text(size: 7pt, weight: 700, fill: fg, tracking: 0.04em, upper(label))
  },
)
#let decided = chip("mark-decided", "Decided", success, rgb("#e3f4ea"))
#let proposed = chip("mark-proposed", "Proposed", azure-text, azure-pale)
#let open-q = chip("mark-open", "Open", slate, canvas)
#let release(v) = chip(none, v, ink, paper)

#let tier-chip(t) = {
  let (label, fg, fill) = (
    ci: ("In CI", success, rgb("#e3f4ea")),
    desk: ("Demo mode", azure-text, azure-pale),
    read: ("Read-only", violet, rgb("#ece7fb")),
    live: ("Live", warn, rgb("#fdf3d6")),
    dear: ("Live, over $1/h", error, rgb("#fbe6e6")),
  ).at(t)
  chip(none, label, fg, fill)
}

// ── Blocks ──────────────────────────────────────────────────────────────────
#let lead(body) = block(above: 4pt, below: 16pt, text(size: 12.5pt, weight: 500, fill: ink, body))

#let callout(kind: "note", title: none, body) = {
  let (icon, label, fg) = (
    note: ("doc", "Note", slate),
    why: ("compass", "Why", azure-text),
    decided: ("check", "Decided", success),
    proposed: ("flag", "Proposed", azure-text),
    open: ("flag", "Still open", slate),
    idea: ("bolt", "Key idea", azure-text),
    warn: ("shield", "Careful", error),
  ).at(kind)
  block(
    width: 100%, inset: 12pt, radius: 12pt, fill: paper, breakable: false, above: 14pt, below: 14pt,
    grid(
      columns: (26pt, 1fr), column-gutter: 10pt,
      box(width: 26pt, height: 26pt, radius: 7pt, fill: white, align(center + horizon, image("figures/icons/" + icon + ".svg", width: 16pt))),
      {
        text(size: 7.5pt, weight: 800, fill: fg, tracking: 0.1em, upper(if title != none { title } else { label }))
        v(2pt)
        set text(size: 9.5pt)
        body
      },
    ),
  )
}

#let pull(body) = block(above: 18pt, below: 18pt, {
  box(width: 36pt, height: 4pt, radius: 2pt, fill: azure)
  v(8pt)
  text(font: display, size: 15pt, weight: 600, fill: ink, tracking: -0.01em, body)
})

#let stats(..items) = {
  let items = items.pos()
  block(above: 14pt, below: 14pt, grid(
    columns: (1fr,) * items.len(), column-gutter: 8pt,
    ..items.map(((big, small)) => block(
      width: 100%, height: 68pt, inset: (x: 10pt, y: 9pt), radius: 12pt, fill: paper,
      {
        text(font: display, size: 18pt, weight: 600, fill: ink, tracking: -0.02em, big)
        v(-6pt)
        text(size: 8pt, weight: 500, fill: slate, small)
      },
    ))
  ))
}

#let cards(columns: 2, ..items) = layout(size => {
  let gutter = 8pt
  let w = (size.width - gutter * (columns - 1)) / columns
  let inner((icon, title, body)) = {
    grid(columns: (22pt, 1fr), column-gutter: 8pt, align: horizon,
      box(width: 22pt, height: 22pt, radius: 6pt, fill: paper, align(center + horizon, image("figures/icons/" + icon + ".svg", width: 14pt))),
      text(size: 10pt, weight: 700, fill: ink, title))
    v(3pt)
    set text(size: 8.8pt, fill: slate)
    set par(leading: 0.6em)
    body
  }
  let all = items.pos()
  let rows = range(0, all.len(), step: columns).map(i => all.slice(i, calc.min(i + columns, all.len())))
  block(above: 12pt, below: 12pt, {
    for (ri, row) in rows.enumerate() {
      let h = calc.max(..row.map(it => measure(block(width: w - 22pt, inner(it))).height)) + 22pt
      if ri > 0 { v(gutter, weak: false) }
      block(breakable: false, above: 0pt, below: 0pt, grid(
        columns: (w,) * columns, column-gutter: gutter,
        ..row.map(it => block(width: w, height: h, inset: 11pt, radius: 12pt, stroke: 0.8pt + rule, fill: white, inner(it)))
      ))
    }
  })
})

#let fig(name, caption, width: 100%) = figure(
  image("figures/" + name + ".svg", width: width),
  caption: caption,
)

// ── Code ────────────────────────────────────────────────────────────────────
#let code-style(body) = {
  show raw: set text(font: "JetBrains Mono", size: 1.0em, ligatures: false)
  show raw.where(block: false): box.with(fill: paper, inset: (x: 2.5pt, y: 0pt), outset: (y: 2.5pt), radius: 3pt)
  show raw.where(block: true): block.with(fill: paper, inset: 11pt, radius: 12pt, width: 100%)
  show raw.where(block: true): set text(fill: ink, size: 8.2pt)
  body
}

// ── Sections ────────────────────────────────────────────────────────────────
#let section-icon = state("section-icon", none)
#let section(icon, title) = {
  section-icon.update(icon)
  heading(level: 1, title)
}
#let chapter-word = state("chapter-word", "SECTION")
#let appendices(body) = {
  counter(heading).update(0)
  chapter-word.update("APPENDIX")
  set heading(numbering: (..n) => {
    let n = n.pos()
    if n.len() == 1 { numbering("A", ..n) } else { numbering("A.1", ..n) }
  })
  body
}

// ── The mark and the name ─────────────────────────────────────────────────────
#let mark(size) = box(width: size, height: size, image("figures/mark.svg", width: size))
#let wordmark(size) = text(font: display, weight: 600, size: size, fill: ink, tracking: -0.03em, [Rubix])

// ── The booklet ─────────────────────────────────────────────────────────────
#let booklet(edition: "", date: none, body) = {
  set document(title: [Rubix · Test plan for v1.0], author: "Chris Demone")
  set page(paper: "us-letter")
  set text(font: sans, size: 9.4pt, fill: body-text, lang: "en", region: "ca")
  set par(justify: false, leading: 0.72em, spacing: 1.1em)
  set list(indent: 3pt, body-indent: 6pt, marker: box(baseline: -1.5pt, rect(width: 4pt, height: 4pt, radius: 2pt, fill: azure)))
  set enum(indent: 3pt)
  set strong(delta: 300)
  show strong: set text(fill: ink)
  show link: set text(fill: azure-text)
  show: code-style

  set table(stroke: (x, y) => (bottom: 0.5pt + border, top: if y == 0 { 0.8pt + rule }),
            inset: (x: 6pt, y: 6pt), align: left + top)
  show table.cell.where(y: 0): set text(weight: 800, size: 7.2pt, fill: slate, tracking: 0.06em)
  show table.cell.where(y: 0): it => upper(it)
  show table: set text(size: 8.6pt)
  show table: set par(leading: 0.6em)

  set figure(gap: 8pt)
  show figure: set block(above: 16pt, below: 18pt)
  show figure.where(kind: table): set figure.caption(position: top)
  show figure.caption: it => {
    set text(size: 8pt, fill: slate)
    set par(leading: 0.6em)
    block(width: 100%, align(left, [#text(weight: 800, fill: azure-text, tracking: 0.04em, [#it.supplement #context it.counter.display(it.numbering)]) #h(4pt) #it.body]))
  }

  // ── cover ──
  page(margin: 0pt, header: none, footer: none, {
    place(top + left, dx: 60pt, dy: 60pt, rect(width: 492pt, height: 5pt, radius: 2.5pt, fill: azure))
    place(top + left, dx: 60pt, dy: 92pt, grid(columns: 2, column-gutter: 10pt, align: horizon,
      mark(40pt), wordmark(32pt)))
    place(top + left, dx: 318pt, dy: 140pt, mark(236pt))
    place(top + left, dx: 60pt, dy: 420pt, block(width: 470pt, {
      text(size: 10pt, weight: 800, fill: azure-text, tracking: 0.25em, [TEST PLAN FOR VERSION 1.0])
      v(12pt)
      text(font: display, size: 40pt, weight: 600, fill: ink, tracking: -0.02em, [Proving Rubix])
      v(6pt)
      text(size: 16pt, weight: 600, fill: ink, [Tests, step-by-step procedures and a budget \ for the one full test pass before v1.0.])
      v(16pt)
      box(width: 56pt, height: 4pt, radius: 2pt, fill: azure)
      v(14pt)
      text(size: 10.5pt, fill: slate, [Every promise Rubix makes becomes a test with a question, a setup and a rule \
        for passing, checked against what Azure itself reports. Most of it runs free in \
        demo mode; the live part is short, scripted and destroyed the same day.])
    }))
    place(bottom + left, dx: 60pt, dy: -60pt, text(size: 8.5pt, fill: slate,
      [#edition #h(6pt) · #h(6pt) #date]))
    place(bottom + right, dx: -60pt, dy: -60pt, text(size: 8.5pt, fill: slate, [Chris Demone]))
  })

  // ── body pages ──
  set page(
    paper: "us-letter",
    margin: (inside: 72pt, outside: 60pt, top: 70pt, bottom: 64pt),
    header: context {
      let p = here().page()
      set text(size: 7.5pt, fill: slate, weight: 600)
      if calc.odd(p) {
        let prev = query(heading.where(level: 1).before(here()))
        let name = if prev.len() > 0 { prev.last().body } else { [] }
        h(1fr); name
      } else {
        box(baseline: 22%, mark(10pt)); h(5pt); [#product · #doc-title]
      }
      v(-3pt); line(length: 100%, stroke: 0.4pt + border)
    },
    footer: context {
      set text(size: 7.5pt, fill: slate, font: "JetBrains Mono")
      let n = counter(page).display()
      if calc.odd(here().page()) { h(1fr); n } else { n }
    },
  )

  set heading(numbering: (..n) => {
    let n = n.pos()
    if n.len() == 1 { numbering("1", ..n) } else { numbering("1.1", ..n) }
  })
  show heading.where(level: 1): it => {
    pagebreak(weak: true)
    v(18pt)
    context {
      let ic = section-icon.get()
      grid(columns: (auto, 1fr), column-gutter: 12pt, align: horizon,
        if ic != none and it.numbering != none {
          box(width: 36pt, height: 36pt, radius: 10pt, fill: paper, align(center + horizon, image("figures/icons/" + ic + ".svg", width: 22pt)))
        },
        if it.numbering != none {
          text(size: 8pt, weight: 800, fill: azure-text, tracking: 0.2em,
            [#chapter-word.get() #counter(heading).display(it.numbering)])
        },
      )
    }
    v(10pt)
    block(below: 10pt, text(font: display, size: 25pt, weight: 600, fill: ink, tracking: -0.02em, it.body))
    box(width: 36pt, height: 4pt, radius: 2pt, fill: azure)
    v(6pt)
  }
  show heading.where(level: 2): it => block(above: 20pt, below: 9pt, sticky: true,
    text(font: display, size: 13.5pt, weight: 600, fill: ink, tracking: -0.01em, it.body))
  show heading.where(level: 3): it => block(above: 14pt, below: 7pt, sticky: true,
    text(size: 10.5pt, weight: 700, fill: ink, it.body))

  body
}

#let contents() = {
  set page(numbering: "i")
  heading(level: 1, numbering: none, outlined: false, [Contents])
  show outline.entry.where(level: 1): it => {
    v(5pt)
    text(weight: 700, it)
  }
  outline(title: none, depth: 1, indent: 0pt)
}

// lined notes pages so the page count (covers included) is a multiple of four, then the back cover
#let back-matter() = {
  if print-mode {
    pagebreak(weak: true)
    context {
      let used = here().page() - 1
      let k = calc.rem(4 - calc.rem(used + 1, 4), 4)
      for i in range(k) {
        if i > 0 { pagebreak() }
        text(size: 8pt, weight: 800, fill: slate, tracking: 0.12em, [NOTES])
        v(14pt)
        for j in range(26) { block(above: 0pt, below: 0pt, height: 22pt, align(bottom, line(length: 100%, stroke: 0.4pt + border))) }
      }
    }
  }
  pagebreak(weak: true)
  page(header: none, footer: none, margin: 60pt, {
    v(1fr)
    grid(columns: 2, column-gutter: 10pt, align: horizon, mark(30pt), wordmark(24pt))
    v(14pt)
    text(font: display, size: 14pt, weight: 600, fill: ink, [Draw your architecture. See what it costs. Deploy it.])
    v(10pt)
    box(width: 40pt, height: 4pt, radius: 2pt, fill: azure)
    v(10pt)
    block(width: 340pt, text(size: 8.5pt, fill: slate, [
      Rubix is open source under the GNU Affero General Public License v3.0 (AGPL-3.0-only). \
      Azure, Microsoft Entra, Terraform, OpenTofu and other product names belong to their owners
      and are used only to describe compatibility.
    ]))
    v(10pt)
    text(size: 8pt, fill: slate, [© 2026 Chris Demone])
  })
}

// ── Tests ───────────────────────────────────────────────────────────────────
/// One test, laid out the same way every time.
#let rtest(id, title, tiers: (), session: none, cost: none, question: [], pass: [], body) = {
  block(above: 22pt, below: 6pt, sticky: true, breakable: false, {
    grid(columns: (auto, 1fr), column-gutter: 10pt, align: horizon,
      box(inset: (x: 7pt, y: 4pt), radius: 7pt, fill: ink, text(size: 9pt, weight: 800, fill: rgb("#50a8ff"), font: "JetBrains Mono", id)),
      text(font: display, size: 14.5pt, weight: 600, fill: ink, tracking: -0.01em, title))
    v(6pt)
    {
      for t in tiers { tier-chip(t); h(4pt) }
      if session != none { release("Session " + session); h(4pt) }
      if cost != none { chip("mark-open", cost, slate, white) }
    }
  })
  block(width: 100%, inset: 12pt, radius: 12pt, fill: paper, breakable: false, above: 8pt, below: 10pt,
    grid(columns: (74pt, 1fr), row-gutter: 8pt, column-gutter: 8pt,
      text(size: 7.5pt, weight: 800, fill: azure-text, tracking: 0.1em, [QUESTION]), text(weight: 600, fill: ink, question),
      text(size: 7.5pt, weight: 800, fill: azure-text, tracking: 0.1em, [PASSES WHEN]), pass,
    ))
  body
}

#let part(label, body) = {
  block(above: 10pt, below: 4pt, sticky: true,
    text(size: 7.5pt, weight: 800, fill: slate, tracking: 0.1em, upper(label)))
  block(above: 0pt, below: 6pt, body)
}

// ── Lab procedures ──────────────────────────────────────────────────────────
#let lab(body, cmd: none, see: none, record: none) = (body: body, cmd: cmd, see: see, record: record)

#let procedure(id, title, materials: [], ..steps) = {
  block(above: 20pt, below: 8pt, sticky: true, grid(
    columns: (auto, 1fr), column-gutter: 10pt, align: horizon,
    box(width: 26pt, height: 26pt, radius: 7pt, fill: paper, align(center + horizon, image("figures/icons/flask.svg", width: 16pt))),
    {
      text(size: 7.5pt, weight: 800, fill: azure-text, tracking: 0.1em, [LAB PROCEDURE · #id])
      linebreak()
      text(font: display, size: 12pt, weight: 600, fill: ink, title)
    },
  ))
  block(width: 100%, inset: 11pt, radius: 12pt, stroke: 0.8pt + rule, above: 6pt, below: 10pt, breakable: false, {
    text(size: 7.5pt, weight: 800, fill: slate, tracking: 0.1em, [MATERIALS AND PREREQUISITES])
    v(4pt)
    set text(size: 9pt)
    materials
  })
  for (i, s) in steps.pos().enumerate() {
    block(breakable: false, above: 9pt, below: 9pt, grid(
      columns: (18pt, 1fr), column-gutter: 8pt,
      box(width: 16pt, height: 16pt, radius: 8pt, fill: azure,
        align(center + horizon, text(size: 8pt, weight: 800, fill: white, str(i + 1)))),
      {
        block(above: 0pt, below: 5pt, inset: (top: 2pt), s.body)
        if s.cmd != none { block(above: 4pt, below: 5pt, s.cmd) }
        let rows = ()
        if s.see != none { rows += (text(size: 7pt, weight: 800, fill: success, tracking: 0.08em, [YOU SHOULD SEE]), s.see) }
        if s.record != none { rows += (text(size: 7pt, weight: 800, fill: azure-text, tracking: 0.08em, [RECORD]), s.record) }
        if rows.len() > 0 {
          set text(size: 8.8pt)
          grid(columns: (78pt, 1fr), column-gutter: 6pt, row-gutter: 5pt, align: (left + top, left + top), ..rows)
        }
      },
    ))
  }
}

// ── The checklist ───────────────────────────────────────────────────────────
// A box to tick on paper or with any PDF markup tool.
#let tickbox = box(baseline: 1.5pt, width: 8.5pt, height: 8.5pt, radius: 2pt, stroke: 0.9pt + slate)
#let check-group(id, title) = block(above: 14pt, below: 6pt, sticky: true, grid(
  columns: (auto, 1fr), column-gutter: 8pt, align: horizon,
  box(inset: (x: 5pt, y: 2.5pt), radius: 5pt, fill: ink, text(size: 7.5pt, weight: 800, fill: rgb("#50a8ff"), font: "JetBrains Mono", id)),
  text(font: display, size: 11.5pt, weight: 600, fill: ink, title)))
#let check-sub(title) = block(above: 8pt, below: 3pt, sticky: true,
  text(size: 7.5pt, weight: 800, fill: slate, tracking: 0.08em, upper(title)))
#let check(body, src: none) = block(above: 3.5pt, below: 3.5pt, breakable: false, grid(
  columns: (12pt, 1fr, auto), column-gutter: 5pt,
  tickbox, text(size: 8.6pt, body),
  if src != none { text(size: 6.5pt, fill: slate, font: "JetBrains Mono", src) },
))
