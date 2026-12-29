# Design system

Rubix looks like one product because every screen draws from the same small set of
tokens: colours, glass surfaces, type, radius and motion. They live in
`frontend/src/styles/tokens.css`; components use the variables, never raw values, so the
light and dark themes and any later rebrand change in one place.

The samples on this page are drawn with the same values as the app. Switch the docs
between light and dark (the sun/moon button in the header) to see both themes.

## Principles

- **The canvas is the hero.** Panels are translucent glass floating over a dark, softly lit
  background, so the diagram always reads first.
- **Colour means something.** Each accent belongs to one part of the system (Azure, the
  diagram, Go, Terraform, cost) and to one meaning in the UI (selection, warning, running,
  success). Colour is never the only signal: every state also has text or an icon.
- **Calm motion.** Things rise, spring and pulse briefly to show cause and effect, and every
  looping animation stops when the system asks for reduced motion.
- **Dense but legible.** 13 px body text, generous line height, numbers in a monospace
  face so columns line up.

## Colour

### Accents

The accents are shared by both themes. Each one is also the colour of its layer in the
[architecture](architecture.md).

<div class="rx-swatches">
<div class="rx-swatch" style="--s:#0078d4"><i></i><div><b>Azure</b><code>--azure</code> <span class="hex">#0078d4</span><span class="use">Primary actions, selection, Deploy</span></div></div>
<div class="rx-swatch" style="--s:#50a8ff"><i></i><div><b>Azure light</b><code>--azure-light</code> <span class="hex">#50a8ff</span><span class="use">Hover, focus, links, compute boxes</span></div></div>
<div class="rx-swatch" style="--s:#ffd54f"><i></i><div><b>IR amber</b><code>--ir</code> <span class="hex">#ffd54f</span><span class="use">The diagram itself; warnings</span></div></div>
<div class="rx-swatch" style="--s:#00bcd4"><i></i><div><b>Go cyan</b><code>--go</code> <span class="hex">#00bcd4</span><span class="use">rubixd; networking boxes</span></div></div>
<div class="rx-swatch" style="--s:#7c4dff"><i></i><div><b>Terraform violet</b><code>--terraform</code> <span class="hex">#7c4dff</span><span class="use">Plan, running steps, data services</span></div></div>
<div class="rx-swatch" style="--s:#69f0ae"><i></i><div><b>Cost green</b><code>--infracost</code> <span class="hex">#69f0ae</span><span class="use">Costs, success, storage boxes</span></div></div>
<div class="rx-swatch" style="--s:#4fc3f7"><i></i><div><b>Electron blue</b><code>--electron</code> <span class="hex">#4fc3f7</span><span class="use">The desktop shell</span></div></div>
<div class="rx-swatch" style="--s:#e5484d"><i></i><div><b>Danger</b><code>--danger</code> <span class="hex">#e5484d</span><span class="use">Errors, Destroy</span></div></div>
</div>

On light backgrounds the bright accents are too pale for text, so text uses the
`--*-text` versions: `--ok-text` #08703d, `--warn-text` #7a5400, `--danger-text` #b4232a, `--violet-text` #5b35d5,
`--azure-text` #0067b8 (in the dark theme these are the accents themselves, except
violet, #b69cff).

### Surfaces and text

| Token | Dark | Light | Used for |
|---|---|---|---|
| `--bg` | <span class="rx-chip" style="--s:#0a0c10"></span> #0a0c10 | <span class="rx-chip" style="--s:#eef2f7"></span> #eef2f7 | App background, under the glows |
| `--bg2` | <span class="rx-chip" style="--s:#0f1218"></span> #0f1218 | <span class="rx-chip" style="--s:#f6f8fb"></span> #f6f8fb | Wells, inputs |
| `--bg3` | <span class="rx-chip" style="--s:#151920"></span> #151920 | <span class="rx-chip" style="--s:#e4e8f0"></span> #e4e8f0 | Raised rows |
| `--border` | <span class="rx-chip" style="--s:#1e2530"></span> #1e2530 | <span class="rx-chip" style="--s:#d0d8e4"></span> #d0d8e4 | Dividers |
| `--text-bright` | <span class="rx-chip" style="--s:#e8f0f8"></span> #e8f0f8 | <span class="rx-chip" style="--s:#111827"></span> #111827 | Headings, values |
| `--text` | <span class="rx-chip" style="--s:#c8d4e0"></span> #c8d4e0 | <span class="rx-chip" style="--s:#2a3548"></span> #2a3548 | Body text |
| `--text-dim` | <span class="rx-chip" style="--s:#8796a8"></span> #8796a8 | <span class="rx-chip" style="--s:#56657a"></span> #56657a | Labels, hints |

### Glass

Panels, menus, the toolbox, inspector and deploy dock are glass: a translucent fill, a
hairline border and a 20 px backdrop blur over two slow-drifting background glows (Azure
blue `--glow-1` and violet `--glow-2`).

| Token | Dark | Light | Used for |
|---|---|---|---|
| `--glass` | rgba(17,21,28,.58) | rgba(255,255,255,.62) | Panels |
| `--glass-soft` | rgba(15,18,24,.42) | rgba(255,255,255,.45) | Secondary panels |
| `--glass-strong` | rgba(22,27,36,.86) | rgba(255,255,255,.90) | Modals, menus |
| `--glass-border` / `-hi` | 14% / 26% blue-grey | 12% / 24% slate | Edges; `-hi` on hover |
| `--node` | rgba(30,37,48,.78) | rgba(255,255,255,.86) | Resource boxes |

<div class="rx-demo">
  <div class="rx-demo__glass">
    <div class="rx-demo__title">Glass panel</div>
    <div class="rx-demo__row">
      <button class="rx-demo-btn">Open…</button>
      <button class="rx-demo-btn plan">Plan</button>
      <button class="rx-demo-btn apply">Deploy</button>
      <button class="rx-demo-btn destroy">Destroy</button>
    </div>
    <div class="rx-demo__row">
      <span class="rx-demo-pill ok"><i></i>Signed in</span>
      <span class="rx-demo-pill warn"><i></i>Expires soon</span>
      <span class="rx-demo-pill err"><i></i>Sign-in failed</span>
      <span class="rx-demo-pill dim"><i></i>Not tested</span>
    </div>
    <div class="rx-demo__row">
      <div class="rx-demo-node" style="--c:#00bcd4"><b>nsg-mgmt</b><small>Network security group</small></div>
      <div class="rx-demo-node" style="--c:#50a8ff"><b>vm-login</b><small>Virtual machine</small></div>
      <div class="rx-demo-node" style="--c:#69f0ae"><b>disk-shared</b><small>Managed disk</small></div>
    </div>
  </div>
</div>

## Type

| Role | Face | Size and weight |
|---|---|---|
| UI and body | **Inter** | 13 px regular; labels 11–12 px, never smaller; buttons 500 |
| Display (page titles, KPIs) | **Space Grotesk** | 28–30 px, 600, tight tracking |
| Code, IDs, CIDRs, prices, logs | **JetBrains Mono** | 11–12 px |

Numbers that sit in columns (costs, CIDRs, ports) are always monospace.

## Shape and spacing

- **Radius:** `--radius` 18 px for panels and modals, 12 px for resource boxes, 16 px for
  containers, 10 px for buttons and inputs, fully round for pills.
- **Containers** (VNet, subnet) are dashed outlines in their category
  colour, so nesting reads at a glance without heavy fills.
- **Resource group badges** are 18 px pills in mono type, on a box's bottom edge or in a container's
  title, in one of six group colours (`.rx-tone-0` to `-5`). Those colours mean "which group" and
  nothing else; in the resource group view they colour the group's outline.
- **Someone else's network** (a company hub, or any existing network) has a dashed edge and no fill,
  is 216 px wide, and shows its firewall inside when it has one. Rubix reads it and never changes it, and the
  box looks that way before anyone reads a label.
- **Resource boxes** are 150 px wide with a thin left edge and a faint tint in their category
  colour, and the icon on the right.
- **Shadows** are soft and low (`--shadow`); the primary button adds an Azure glow.

## Motion

| Token / animation | Value | Used for |
|---|---|---|
| `--spring` | cubic-bezier(.3, 1.35, .4, 1) | Buttons and boxes lifting on hover (a slight overshoot) |
| `--ease-out` | cubic-bezier(.2, .8, .2, 1) | Panels and menus appearing |
| `rx-rise` | 0.4 s | Panels and modals rising into place |
| `rx-pulse` | loop | A box glows violet while it's being deployed |
| `rx-ping` | 1.8 s loop | The dot on a healthy status pill |
| `rx-drift` | slow loop | The background glows |

Every looping animation is switched off under `prefers-reduced-motion: reduce`.

## Resource icons and categories

Each resource type has an icon kind (`frontend/src/components/canvas/iconKinds.ts`). If
the user has downloaded or imported the Azure icon pack ([Azure icons](icons.md),
kept by rubixd and served as SVG text from `GET /icons/azure`) they're used; otherwise Rubix draws its own line glyphs. The box's accent colour comes
from its category:

| Category | Colour | On the canvas | In the toy | Kinds |
|---|---|---|---|---|
| Networking | Cyan | `--go` #00bcd4 | #00a9c4 | VNet, existing network (a hub), subnet, NSG, load balancer, NAT gateway, route table, Azure Firewall, Bastion, private endpoint, private DNS zone |
| Compute | Blue | `--azure-light` #50a8ff | #3f9cf5 | VM, scale set |
| Storage | Green | `--infracost` #69f0ae | #3fcf8e | Managed disk, storage account, file share, Lustre |
| Data | Violet | `--terraform` #7c4dff | #8b63ff | (databases, later) |
| Security and identity | Yellow | `--ir` #ffd54f | #f2b91f | Key Vault, managed identity, custom role, Entra principal |
| Management | Slate | `--text-dim` | #8b9bb0 | Resource group, Log Analytics |

**The category decides the colour, never the resource.** A new resource type picks one of these six and takes its colour
everywhere: the box, the badge, the toy and the **Colours** key on the canvas. The toy's shades are a little deeper, because
they fill whole blocks. The mark on a toy piece is always near-black (#0d1420).

## Templates

The start screen shows every template twice: a small icon in the list, and a large picture of what's in it.

### Icons

The logo's ring with one drawing inside, in white, cyan and slate. The drawing reaches 70% of the way to
the ring, so it never touches it. Your own templates get the logo's cube.

![The icons of the nine built-in templates, and the cube for your own](assets/design/template-icons.svg)

### The toy

The big picture is a toy model of the diagram. Nobody draws it by hand: `frontend/src/lib/toy.ts` builds it from the
diagram, so a template you save gets one too. Each kind of resource has a piece:

![One piece for each kind of resource](assets/design/toy-pieces.svg)

- **Networks and subnets are plates**, and what's inside stands on them.
- **Colour is the category's**, as on the canvas. Two pieces break the rule on purpose: a firewall is brick, because
  everyone knows what a wall does, and a company hub is grey, because it isn't yours.
- **Shape comes first, the glyph second.** A managed disk is a hard drive with its lid off, a scale set is
  a row of servers one behind the other, Bastion is a gatehouse. The rest are
  blocks with their canvas glyph on top.
- **Badges stay off.** Resource groups, NSGs, route tables and DNS zones aren't pieces, and identities show only when
  there's nothing else.
- **Map** shows the same layout flat, from above.

A new resource type gets a glyph in `iconKinds.ts` first, and a piece of its own in `toy.ts` only if its shape
says something the glyph doesn't. Then run `node scripts/docs-diagrams/pieces.mjs` to redraw this page's pictures.

## Diagrams in the docs

The docs' diagrams use the same boxes: a rounded panel, an edge in the category's colour, a name, and one line under
it. `scripts/docs-diagrams/make.py` draws each one twice, for the dark and the light theme.
The lessons' map uses them too.

## Status colours

| State | Colour | Where |
|---|---|---|
| Error | Danger | Review errors, failed steps, Destroy |
| Warning | IR amber (`--warn-text`) | Review warnings, expiring sign-ins |
| Running | Terraform violet | Deploy steps in progress, boxes being changed |
| Done / healthy | Cost green (`--ok-text`) | Finished steps, signed-in connections, clean Review |
| Info / selected | Azure light | Information findings, selection |

## Brand

- **Mark:** a hexagonal ring of 30 coloured triangles around an isometric cube
  (`frontend/src/components/brand/RubixMark.tsx`), with the lowercase *rubix* wordmark.
- **Diagram files:** `.rbx` documents use a dark page with the cube mark and an *RBX*
  label; the label is dropped at 16–32 px.
- **Docs site:** Material for MkDocs with Azure blue as the primary colour, the same Inter
  and JetBrains Mono faces, and a dark navy header in dark mode
  (`docs/assets/stylesheets/rubix.css`).

## Adding to the system

1. Add a token to `tokens.css` in **both** themes, with a `--*-text` version if it will be
   used for text on light backgrounds.
2. Use the variable in components; don't hard-code a colour, radius or duration.
3. Give any looping animation a `prefers-reduced-motion` override.
4. Check contrast in both themes (4.5 to 1 for text, 3 to 1 for icons), and update this page.

## Interaction

- **Keyboard:** everything the mouse can do has a way by keyboard, and whatever has the keyboard
  shows a ring (`--focus`). Dialogs use `components/shell/Modal.tsx`: Esc is the safe way out, Tab
  stays inside, and focus returns to where it was.
- **Targets** are at least 24 by 24 px.
- **Panels don't rearrange the diagram.** Opening one slides the canvas only as far as it takes to
  keep the selected box in view, and never changes the zoom.
- **Plain words:** labels say what happens (*Start OpenTofu*, not `init`), and every error says what
  to do next.
