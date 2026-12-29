# Saving and opening

Diagrams are saved as `.rbx` files: the diagram with its layout. Inside it's readable JSON,
so you can keep diagrams in git next to your other infrastructure code and diff them.
Rubix also opens `.json` diagram files.

## The start screen

When Rubix opens (and from **File › New from Template…**, ++cmd+shift+n++ / ++ctrl+shift+n++):

- **Blank diagram:** an empty canvas. Open the toolbox (++cmd+k++ / ++ctrl+k++) and
  add a virtual network. Its resource group is made with it.
- **Open…:** a `.rbx` file.
- **Recent:** the last files you opened or saved, in a row above the templates.
- **Templates:** the ones that ship with Rubix, simplest first, then **My templates**, your own
  starting points (below). Pick one to see it as a **Toy** or a **Map**, with its price and what
  you fill in; **More info** has the whole description. **Use this template** (or a double-click)
  opens it as a new diagram. ++up++ and ++down++ move through the list.

## Save and open

| Action | macOS | Windows / Linux |
|---|---|---|
| New | ++cmd+n++ | ++ctrl+n++ |
| Open… | ++cmd+o++ | ++ctrl+o++ |
| Save | ++cmd+s++ | ++ctrl+s++ |
| Save As… | ++shift+cmd+s++ | ++ctrl+shift+s++ |

They're in the **File** menu too, with **Open Recent**. The first save of a new diagram asks
where to put it.

A dot after the diagram name in the top bar (and `●` in the window title) means there are
unsaved changes. Rubix asks before anything would replace them: closing the window,
**New**, **Open** or picking a template. You can **Save**, **Don't Save** or **Cancel**.

!!! note "In a browser"
    When Rubix runs in a web browser rather than the desktop app, Chrome and Edge show
    their own save and open dialogs, so you pick where the file goes, and **Save** writes
    back to that file. Other browsers ask for a name and download the file. Recent files
    are kept in the browser's storage. The **File** button in the top bar has the same
    commands as the desktop menu.

## Opening from Finder or File Explorer

Installing Rubix registers `.rbx` files with it: they show the Rubix document icon, and
double-clicking one (or **Open With › Rubix**, or dropping it on the Rubix icon in the Dock)
opens it in Rubix. If Rubix is already running, the file opens in that window; unsaved
changes there get the usual **Save / Don't Save / Cancel** first.

!!! note "Linux"
    Double-clicking works once the `.deb` is installed. The file icon is the desktop's
    generic document icon for now.

## Autosave and recovery

While there are unsaved changes, Rubix copies your work every few seconds. If it closes
unexpectedly, the next launch offers **Restore unsaved changes?**: **Restore** brings the
diagram back (still marked unsaved, so save it), **Discard** throws the copy away. Saving
or choosing **Don't Save** removes the copy.

## My templates

**File › Save as Template…** keeps the current diagram as a starting point, with a name,
a description and tags. Templates appear under **My templates** on the start screen;
picking one opens a new, unsaved copy, so the template itself never changes.

The toy model and the map beside your template are drawn from the diagram itself, so there's no
picture to make. The description you type shows under **More info**.

Pick one there for **Rename**, **Export…** (a `.rbx` file to share) and **Delete…**.
**Import…** adds a template from a `.rbx` file someone shared with you.

## The file format

An `.rbx` file is the diagram as plain JSON text, so it can live in git and be reviewed
like code. Rubix writes it the same way every time:

- the diagram, its metadata, each resource and each connection keep a fixed key order
  (id, type, name… for a resource); other settings are in alphabetical order
- positions and sizes on the canvas are whole pixels, so moving a box by less than a
  pixel doesn't change the file
- empty values are left out, and each value is on its own line

So saving a diagram you haven't changed gives the same file apart from `updated_at`,
and a real change (say an NSG rule's source) shows up as a one- or two-line diff.
Resources stay in the order the editor keeps them in.

### Shared settings, and Azure's own

A resource's `properties` hold what means the same on any cloud. What only Azure has, or what has Azure's own names, is
under `azure`:

```json
"properties": {
  "azure": {
    "size": "Standard_B1s"
  },
  "os": "ubuntu-22.04"
}
```

This is format 2, from Rubix 0.9. An older file is upgraded when you open it, and saved in the new form: what it deploys
doesn't change. Rubix 0.8 can't open a file saved by 0.9. It says so, and asks you to update.

## Where things are kept (desktop)

Your diagrams are wherever you save them. Rubix's own files live in its data folder
(`~/Library/Application Support/Rubix` on macOS, `%APPDATA%\Rubix` on Windows,
`~/.config/Rubix` on Linux):

| File | What |
|---|---|
| `recent.json` | The last 10 files |
| `recovery.json` | Unsaved work, until you save or discard it |
| `templates/` | My templates |
| `connections/` | [Connections](connections.md#where-things-are-kept), without their secrets |
| `packs/` | Your [rule packs](rules.md#adding-your-own-packs) |
| `state/`, `state-backups/` | [State](state.md), encrypted |
| `deployed/`, `history/`, `deploy-log.jsonl` | [Deployed versions](production.md#where-rubix-keeps-it) and the record of every run |
| `chats/` | [Chats with the Assistant](assistant.md#earlier-chats), by diagram, until their days run out |

Rubix only writes to files you picked in a dialog, opened, or saved before.
