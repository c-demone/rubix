# Changelog

All notable changes to Rubix are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow
[semver](https://semver.org).

## [Unreleased]

### Added
- **The Download page has a card for each guide (PDF)** once a release comes with them, and downloads `rubixd` for your system
  directly instead of pointing at a list of files.
- **The lessons keep themselves up to date.** CI does them all in the app on every pull request, and a new *Film the lessons*
  workflow makes the films again and puts them on the docs site: with a button, and after every release.
  [Making lessons](docs/lessons.md) explains how to re-make, change and add them.
- **Lesson 8 writes a rule from nothing**: where to save it, what each part means, testing it with `rubixd`, and picking it
  in Settings. **New lesson 9, *A function of your own*,** goes from a Go function and its test to a rule that uses it.
- **Films for every lesson**, one to two minutes each, narrated, with captions, closing on the Rubix mark. They show on the
  Learn pages once they're published.
- **The guides as booklets, on the docs site.** Learn links the newest user and developer guides (PDF), and All versions has
  the guides for each version. Both appear by themselves once a release has them.
- **Your architecture as a toy model, for presentations.** **File › Export…** now offers the toy picture and the flat map of
  your own diagram, as PNG or SVG: light or dark, with or without names, a colour legend and a background.
- **A company hub has its own piece** in the toy picture of a diagram, with its firewall on top when it has one.
- **New marks for scale sets and managed disks**, on the canvas and in the toy: servers layered from the lower left to the
  upper right, and an open hard drive.
- **Design system page:** the template icons, every toy piece and how they're chosen, and how someone else's network looks.
- **Guardrails for your company**: [a docs page](docs/guardrails.md) for security and platform teams, and a
  [starter rule pack](examples/packs/security-baseline.yaml) of nine rules to edit and roll out.
- **[Where Rubix is going](docs/roadmap.md)**: Azure today, AWS next, Google Cloud later, and what moving a design between
  clouds will and won't do.
- **A live demo to give yourself**: fifteen minutes from a template, through the company's rules and into its hub, to a deployment, with the Assistant and an outside agent on the way, as slides with the clips inside, a
  one-page run sheet and the diagram to start from. [How to build it](docs/demo.md#the-live-demo).
- **[Learn Rubix](docs/learn/index.md)**: nine short lessons on the docs site, drawn as a diagram, with the steps
  written out and diagrams to practise on. Each lesson has room for a film, with captions and full screen, which shows
  once it's published. A script does every step in the real app, so the lessons can't quietly go out of date.
- **Demo mode in the installed app.** Try everything without an Azure account: **or try a demo** in the top bar,
  **Settings › General**, or the Help menu. Rubix restarts with simulated sign-in and deploys until you close it.
  The docs already described it, but only a copy run from source had it.
- **[Who secures what](docs/who-secures-what.md)**: a docs page on what your organisation, Rubix and you each
  protect, how to allow Rubix only from company computers, and every address Rubix connects to.
- **Your organisation's hub firewall.** Fill in the firewall's private IP on an existing network and it's
  drawn in the hub's box. One button sends all your subnets' internet traffic through it, and the routes
  follow if its address changes. The request for the platform team now lists the firewall rules your
  design needs too: update servers, sign-in, storage and key vaults, and anything you add.
- **Virtual WAN hubs.** Paste a Virtual WAN hub's ID on an existing network: Rubix asks its owner for the
  connection, or creates it if you have rights there, and knows that a secured hub gives your subnets
  their route to its firewall.
- **Your organisation's shared private DNS.** Tell the hub which resource group holds the shared
  privatelink zones, and your private endpoints register there instead of in zones Rubix makes. It works
  with an Azure Policy that registers them, sets the organisation's DNS servers on your networks, and the
  request for the platform team asks for the rights and links the zones need.
- **Resource groups that work the way Azure does.** Resources in one virtual network can now be in
  different resource groups. The group is a setting on each resource: a VM follows its network's group
  unless you pick another, and a coloured badge shows where it differs. Click a badge, or **View ›
  Resource groups**, to see the same boxes by group, and drag one onto another group to move it. The
  virtual network is now the outermost box. Diagrams you already have open with the same groups and
  deploy exactly the same. Saving one writes `resource_group` in place of the old box, so it needs
  this version or newer to open.
- **`group(resource)`** for rules: the resource group something deploys into. A rule that used
  `parent()` on a virtual network to find its resource group should use this instead.
- **Actual costs.** The Costs page shows what Azure has billed for a deployed diagram beside its
  estimate: this month so far, what the month is on course for, a bar a day, and each resource's
  share. A VM's disk and public IP count towards its box, and anything else in the resource group
  is listed too. It comes from Azure Cost Management with the connection you already use (Reader or
  Cost Management Reader), and only reads. A diagram that was never deployed is never asked about.
- **Chat history.** Each diagram keeps its own chats with the Assistant: open it again, even after
  quitting Rubix, and the last chat is back. The clock at the top of the chat lists earlier ones to
  reopen or delete. Settings › Assistant sets how many days to keep them (30 unless you change it; 0
  saves none) and can delete them all. Chats stay on your computer and never hold your API keys.
- **Download page** on the docs site: the newest release for macOS, Windows and Linux, with your own
  platform offered first, and an **All versions** page for older ones. Both are filled from GitHub
  Releases; every release rebuilds the site, and each build checks that the links work.

- **Your first rule**, a worked example in the docs: one Review rule built from scratch, with the
  mistakes everyone makes on the way, then a new function for rules to call. It's an appendix in both
  PDF guides. The developer guide also gains the rules reference and a chapter on rules, functions and
  fixes in Go.
- **Training videos, first lesson.** `scripts/training` films a lesson from the real app, paced by a
  recorded voice, with captions. Lesson 4, *Catch problems early*, has a practice diagram.
- **`cidr_within(inner, outer)`** for rules: is one address range inside another, as in "SSH only from
  the company network".

- **A quick first answer on issues.** New bug reports and requests are sorted automatically within minutes, and you're asked
  for anything that's missing. A person decides what happens next.

### Changed
- **Diagram files are ready for a second cloud (format 2).** What only Azure has now sits under `azure` in a resource's
  properties, apart from what every cloud shares. Older files are upgraded when you open them, and deploy exactly the same.
  Rules written for the old form still work. **Rubix 0.8 can't open a file saved by this version;** it says so.
- **Joining a hub makes sense when you work alone.** The app now says "the hub's owner", not "the platform team", and
  the docs start with whose hub it is: one you draw, one you own already, or someone else's.
- Check connectivity says **Up to the hub's firewall** when traffic goes to a firewall someone else owns.
  It said "Blocked", which Rubix can't know.
- A box added out of sight slides into view, and a new existing network lands above the design.
- **Grants** in the top bar is now **View**: Network, Resource groups or Access, and the grant lines.
- A box added outside a network gets a resource group by itself, so a blank diagram can start with a
  virtual network.
- In the PDF guides, code is easier to read: lighter colours, and `!=` and `>=` look like what you type.
- **Docs, reviewed page by page.** The menu follows the work: design, check and cost, deploy and
  operate, the Assistant. The long editing page is now four (the canvas; compute, storage and logs;
  networking; identity, access and secrets). Steps, screenshots and version numbers match the app.
  Tests fail if a rule or template isn't in the docs.
- **The box you're editing stays in view.** When the side panel opens over it, the canvas slides just
  enough to show it. The zoom and the rest of the diagram stay as you left them.
- The deploy dock names the engine you use (*Start OpenTofu*) and says in plain words what each step
  does, instead of `terraform init` and `terraform plan`.
- The smallest text in the app is 11 px (it went down to 9).
- **The Costs page has real numbers.** It used to show sample data; now it's the open diagram's own
  estimate, by category and by resource, with its budget. Click a resource to find it on the canvas.
- **A new start screen.** Templates are a short list, grouped and simplest first, each with its own
  icon. Picking one shows it as a toy model or a flat map, with one line about it, the price and what
  you fill in; **More info** has the full description. Up and down move through the list, a
  double-click opens one. Your own templates get a picture too, drawn from the diagram itself.
- **Headers stay inside their box.** A resource group's, network's or subnet's header no longer runs
  past its edge: when it's narrow, NSG and route table badges show just their icon (the name on
  hover), then the address range goes, then the name is shortened.
- **The top bar stays on one line** down to a 1080 px window. Long diagram and subscription names
  are shortened, whole on hover.
- **SSH or RDP open to the internet is your call.** It still shows red in Review, but outside production **Deploy anyway**
  is offered once you've been told the risk. A rule from a pack still stops everyone. See [Review](docs/review.md#plan-and-deploy).
- **One panel on the right, with tabs.** The inspector, Review and the Assistant share one panel
  instead of covering the canvas side by side. Opening one brings it to the front and keeps the
  others behind it, each with its own ✕. Closing the Assistant's tab keeps the chat and what you
  were typing; the Review tab shows its count and the Assistant tab shows when it's working.
- The rules engine's library, cel-go, moved to `cel.dev/cel-go` and is now 0.33.5 (was 0.30.0).
  Dependabot can update it again. TypeScript is held below 6.1 until typescript-eslint supports newer.

### Fixed
- **Load balancers no longer offer "Application (layer 7)".** It built the same layer 4 load balancer as "Network". Saved
  diagrams that have it open as before, and deploy the same.
- **Explain in demo mode** explains the finding. One that mentioned a hub or a firewall made the demo assistant propose a
  whole new network. It also no longer says a design is clean when your own rules still object to it.
- **Review errors stop Plan and Deploy in the backend too**, not only in the window, so a company rule holds however a run is
  started. Destroy still works.
- **New security groups and route tables get a name Azure accepts**: `nsg-1`, not `nsg 1`.
- The Assistant reads the diagram as it is when you ask. A change made in the half second before was missed.
- Check connectivity no longer stays on *Checking…* when you change the question while it's working.
- Esc closes a dialog after a button in it has finished working, such as **Add pack…** in Settings.
- **The Assistant no longer sends IDs or secrets that are in the diagram.** Subscription, tenant and object
  IDs, email addresses, passwords, SSH keys and VM scripts are swapped for stand-ins before anything goes to
  the AI provider, and swapped back in its answers and proposals. The docs said IDs weren't sent, but the
  open diagram included them. **Affects v0.8.0 only**, the first version with the Assistant, and only if you
  set it up with a provider outside your own computer or network. If you did, treat any secrets in those
  diagrams as shared and change them.
- Opening a diagram no longer cuts off the title of its outermost box.
- **Working by keyboard.** The box or line you've reached with Tab has a ring, as does every button and
  field. Enter on a button presses it even when a box is selected (it opened the inspector instead).
  Every dialog closes with Esc, keeps Tab inside and gives the keyboard back when it closes.
- **Easier to read.** In the light theme, network and subnet names, prices, warnings, *OK* and *Destroy*
  are darker, and the pale icons too; *Destroy* is brighter in the dark one. The dock's tabs, the
  environment chip and other small buttons are at least 24 px high.
- A `.rbx` file or template whose resources leave out empty `properties` opens, instead of failing
  with "Cannot read properties of undefined".
- The Connections page drew its cards on top of the page's title, and the Costs page's legend sat at
  the bottom of the chart: each shared a style name with a part of the canvas. A test now stops two
  parts of the app from using the same name.
- The dock no longer shows deploy steps and progress when it was opened for a terminal.
- The Assistant's thinking mark keeps the logo's full colours, so it doesn't look grey.
- **A company's rule packs can't be skipped with an environment variable.** `RUBIX_PACKS_DIR` replaced the machine-wide
  folder; now it adds to it. On your own computer, with no company packs, nothing changes.

## [0.8.0] - 2026-12-19

### Added
- **In-app updates.** Rubix checks GitHub Releases on start and every few hours (Settings › General ›
  Updates, with Check now). On Windows and the Linux AppImage the new version downloads in the
  background and installs on restart; on macOS and the .deb, Rubix tells you it's out and opens its
  download page (in-place updates there need code signing, which comes after v1.0). Releases now
  carry the update feed (`latest*.yml`).
- **Design doc.** File › Write Design Doc… (or *Design doc* in the Assistant) writes a design document
  for the open diagram, whether drawn, opened from a file or built by the assistant: overview with
  the diagram's picture, resources, network flows (from the network model), every NSG rule, security
  posture and Review's findings, cost line by line, and how to deploy and run it. Rubix computes every
  number; the model writes the prose, and any sentence with a number Rubix didn't compute is left out.
  Download as Word, PDF or Markdown (zipped with the picture).
- **Icons in exported pictures.** File › Export (PNG, SVG) and the design doc's picture draw each
  box's icon as the canvas does: the Azure pack's icons when that set is on, otherwise Rubix's glyphs.
  Private endpoints show their icon instead of an empty circle, and long names stop short of the icon.
- **Assistant builds from a statement.** Describe what you need and it drafts the whole design;
  before you see it, Rubix validates it, runs Review and checks connectivity for the flows it says must
  work or stay blocked, and sends problems back until the draft is clean. The chat shows each draft
  sent back. Warnings stay only with a reason you'll read; after four drafts you see the last one with
  what's left. The assistant follows a design playbook (NSG per subnet, no public IPs, Bastion, NAT,
  private endpoints, managed identities, zones, reference-architecture layout).
- **Explain** on every Review finding opens the Assistant with it: what it means for this design, why
  it matters and the smallest fix.
- **New tools for the assistant and AI agents:** `check_design`, `estimate_cost` (Rubix's price
  estimate), `live_options` (sizes, disks and regions the diagram's subscription can use) and
  `last_plan` (what the last Plan would change). `propose_change` now takes the flows to check and
  warnings to keep, and runs the same checks.
- **Assistant eval set**, run in CI against a scripted model, plus `go run ./cmd/assistanteval` to run
  it against a real provider. The demo assistant explains findings and builds a few designs through
  the real checks.
- **Assistant, backend.** Providers for Anthropic Claude, OpenAI GPT, Google Gemini, GitHub Copilot
  (GitHub Models) and local models (Ollama or OpenAI-compatible); keys in the OS keychain; an agent
  loop that uses the MCP server's tools in-process and streams the chat. A demo-mode assistant runs
  Review without a key.
- **Assistant chat.** The chat beside the canvas streams answers, shows each step it takes (Ran Review,
  Checked connectivity, Proposed a change), counts tokens, and can be stopped; its changes are
  proposals on the canvas. While the model thinks, a small Rubix mark turns, with a wave running
  round its ring in the logo's colours. New **Settings › Assistant** tab picks the provider and model and saves
  keys to the OS keychain.
- **Entra sign-in for scale sets** (optional, off by default): the same Sign-in section as VMs
  adds the sign-in extension to every instance and turns on the scale set's identity; the three
  Entra sign-in checks in Review now cover scale sets.
- **Azure CycleCloud template.** The CycleCloud server from its Marketplace image (plan and
  terms), Microsoft's Orchestrator role on the resource group through a managed identity, a
  private locker with a reader identity for nodes, server and node subnets with NAT egress, Bastion
  and Log Analytics. Connectivity-tested; new *Azure CycleCloud* page.
- **Your own VM images.** VMs and scale sets can boot a managed image or Compute Gallery image by
  resource ID, or any Marketplace image by URN, with its purchase plan and (optionally) accepting
  its terms. Preflight checks it exists, is in or replicated to the region, and that the terms are
  accepted (`preflight.image`).
- **Small-business web app template.** Public load balancer (443 only) to two web servers in two
  availability zones, NAT egress, private Key Vault and zone-redundant storage read by a managed
  identity, Log Analytics and a USD 200 budget. Connectivity-tested.
- **Secure HPC landing zone template.** Hub (Azure Firewall with a domain allow-list, Bastion,
  Log Analytics) and an HPC spoke (login, Slurm controller, compute scale set, private storage
  and Key Vault) with no public IPs. Connectivity-tested; new *Templates* page.
- **MCP server.** `rubixd mcp` lets an AI agent (Claude Code, Claude Desktop, VS Code, Cursor)
  read diagrams and templates and run Rubix's checks: describe the format, read, validate,
  review (with your rule packs), compile and check connectivity. With the app open, agents work on
  the open diagram and **propose changes** you accept or reject on the canvas (one undoable edit);
  a chip shows when an agent is connected. A skill file teaches agents the format. See *Using
  Rubix with your AI agent*.
- **Check connectivity.** Right-click a machine or load balancer › Check connectivity… asks the
  network model whether traffic gets between two boxes (or the internet) on a port, says why, and
  draws the path on the canvas. Checks again as you edit. Also `POST /connectivity`.
- **Export.** File › Export… saves the diagram as a PNG or SVG picture (light or dark, with the
  colour legend if you ask for it) or as a draw.io file, with containers as groups.
- **OpenTofu engine.** Rubix now runs **OpenTofu** by default (MPL 2.0, Linux Foundation);
  **Terraform** stays selectable during the move and will be removed later. Settings ›
  Engine picks the engine and, optionally, its binary's path; otherwise Rubix looks on
  PATH and in the usual install folders (`/opt/homebrew/bin`, `/usr/local/bin`,
  `~/.local/bin`), so an app opened from the Finder finds Homebrew's. Version **1.11 or
  later** is required for either engine: checked at start (a notice over the canvas says
  what to install) and before every run, which stops with the same message. Demo mode
  needs neither. `GET /engine`, `PUT /engine`; the choice is kept in `engine.json` in
  the data folder.
- **Encrypted state.** State (which holds secrets: generated passwords, storage and Log
  Analytics keys) is no longer kept in plain text. rubixd is the engine's `http` backend
  for each run (127.0.0.1, a new port and token per run) and stores each state encrypted
  with AES-256-GCM under a fresh data key, wrapped by a key Rubix creates in the OS
  keychain: `state/<diagram id>-<connection id>.rbxstate` in the data folder. Runs hold a
  lock, so two runs can't write the same state. State backups are the encrypted files.
  The format is documented (*Where state lives*) and `rubixd state list` / `rubixd state
  pull <key> [--decrypt]` read it without the app. Demo mode keeps no state.
- **Shared state in Azure Storage.** Settings › State › *This diagram* keeps its state in
  an Azure container instead of on this computer: one encrypted blob per diagram, its data
  key wrapped by a **Key Vault key** (RSA-OAEP-256), so reading it needs both the blob role
  and Key Vault Crypto User. Runs take a 60 s lease on `<diagram id>.lock`, renewed while
  they run; a second person is told who holds it. Rubix signs in with the deploying
  connection's Entra ID tokens, never storage keys. Saved in the `.rbx` as
  `metadata.state` (names only). Local state moves there on the next run (written, read
  back, then removed locally); state in both places stops the run.
- **State storage templates.** *State storage (personal)*: a storage account (keys off,
  versioning, 30-day soft delete, ZRS) with a `tfstate` container and a key vault with a
  `state` key. *State storage (enterprise)*: production and non-production accounts and
  vaults, a container and a key per team, logs to a workspace, delete locks. New page:
  *Platform teams: shared state* (layout, roles per team, onboarding, rotation, recovery).
- Storage accounts: **Soft delete (days)** and **Containers** (private, created through
  Azure Resource Manager). Key vaults: **Keys** (RSA 3072, wrap/unwrap only; Rubix grants
  the deploying account Key Vault Crypto Officer to create them).
- **`rubixd rules check PACK.yaml [DIAGRAM.rbx …]`**: checks a pack loads next to the
  built-in one and prints its findings on each diagram; exits 1 on a load error or an
  error-level finding, for a pack repository's CI.
- Rule messages can use `{region}`.
- **Boxes coloured by category** (networking, compute, storage, data, security and
  identity, management): a thin left edge and a faint tint, with a **Colours** chip in the
  canvas corner that opens the legend for the categories in use. Settings › Appearance ›
  *Colour boxes by category* turns it off.
- **Support basics.** Issue forms for bugs (with a Diagnostics box), feature requests and
  new Azure services (blank issues off; security reports go to private advisories); a PR
  template; `SECURITY.md`, `SUPPORT.md`, `CONTRIBUTING.md`; labels kept in
  `.github/labels.yml` and synced by a workflow; Dependabot weekly and grouped (Go, npm,
  Actions; docs monthly). Help › Report a Problem… opens the bug form.
- **Tags and required tags.** Settings › Tags sets the diagram's tags (on everything it
  deploys) and its required tags (with allowed values, `Environment: dev, test, prod`).
  Every taggable resource has **Tags** in the inspector (Advanced); a resource group's go
  on everything in it, and a resource's own win. Review: `tags.required` (a group lacks a
  required tag; Fix adds the first allowed value) and `tags.value` (a value that isn't
  allowed), both errors.
- **One versions file and shipped lock files.** `backend/versions/versions.go` sets the
  engine minimum (1.11) and every provider constraint; the compiler writes
  `required_providers` from it (and now `required_version = ">= 1.11.0"`). Lock files per
  engine (`backend/versions/locks/`, hashes for macOS, Linux and Windows) are copied into
  each run, so init installs the same builds everywhere. `make lockfiles` (or the
  *lockfiles* workflow) regenerates them; CI checks they match.
- **Restore state and force unlock.** Settings › State › *State now* lists the open
  diagram's kept states (the last 20 on this computer; every blob version in Azure) and
  who holds its lock. **Restore…** makes an earlier one current (next serial, lineage
  checked; the replaced state stays restorable) and **Force unlock…** breaks a stale lock;
  both need the diagram's name and are written to the deploy log. `POST /state/info`,
  `/state/restore`, `/state/unlock`.
- **State checks before every run** (and in Review, with a connection chosen): the
  shared-state storage account takes Entra ID only, has no anonymous access, keeps blob
  versions and soft-deleted blobs; the vault has purge protection and uses RBAC. Failures
  stop a production Deploy and are warnings otherwise; an account or vault the connection
  can't see is a warning. When a diagram has storage accounts, Review and the log also say
  if the connection deploys as Owner or Contributor (storage keys then reach state) rather
  than *Rubix Deployer*.
- **Rule packs.** Settings › Rule packs lists the built-in pack, **institution** packs
  (from a folder an administrator manages: `/Library/Application Support/Rubix/packs`,
  `%ProgramData%\Rubix\packs`, `/etc/rubix/packs` or `RUBIX_PACKS_DIR`; always on) and
  **your** packs: **Add pack…** takes a `.yaml` or a `.zip` with one, checks it (format,
  expressions, ids not already used) and adds it to Review for every diagram; yours can be
  turned off or removed. A pack that stops loading is skipped and shown with the reason.
  `GET/POST /packs`, `PATCH/DELETE /packs/{slug}`. *Writing rules* documents it.
- **Production on local state:** Review warns (`state.production-local`); Settings › State
  › *Production diagrams must use shared state* makes it an error and refuses the Deploy.
- **Rubix deployer role** template: a custom role to deploy with (Contributor plus role
  assignments, custom roles and delete locks; never storage keys or SAS), so the azurerm
  provider leaves storage account keys out of state. Deploy it once per subscription as an
  Owner, then assign it to the connection's identity. See *Where state lives › Keeping
  secrets out of state*.
- **Settings in tabs:** General (connections, currency, deployed versions kept, line
  labels, assistant), Engine, State (where state is kept today; encryption and shared
  state come next), Appearance (theme, icons) and Help (Copy diagnostics).

### Docs
- **Diagrams are SVGs** drawn by `scripts/docs-diagrams/make.py` (`make diagrams`), in
  light and dark versions that follow the reader's colour scheme; they replace the
  Mermaid diagrams (architecture, editing, compiling, deploying, production changes,
  terminal). New ones for rule packs, a rule's path to a finding, and state. CI checks the
  SVGs are up to date.
- *Writing rules*: a complete example pack (`examples/packs/contoso-standards.yaml`,
  tested in CI), testing a pack, a CI workflow for a pack repository, and a Go test for a
  built-in rule (shown from a real test file).

### Changed
- **Upgrading:** the first run of each diagram encrypts its plain `terraform.tfstate` into
  the store and deletes the plain copy (the dock says so); plain backups in
  `state-backups/` are encrypted when rubixd starts. Encrypted state can only be read with
  this computer's keychain key, as the same user.
- CI validates and tests the golden output and every template with both OpenTofu and
  Terraform 1.11 (was Terraform 1.9.8 for the template tests).
- Copy Diagnostics reports the engine and its version (`engine`, was `terraform`).
- The provider lock file is read for both registries (`registry.opentofu.org` and
  `registry.terraform.io`), so the azurerm 3 → 4 move still happens after switching
  engines.

### Fixed
- **The app went blank when a diagram opened** (since the category colours): the legend chip's store
  selector built a new list each time, and React stopped with "Maximum update depth exceeded".
- **Requests with PUT were blocked** by the API's CORS rules: sharing the open diagram with agents
  and saving the engine path in Settings › Engine never reached rubixd.
- New **smoke test** in CI (`make smoke`) opens the real app in Chrome and fails on any page error,
  plus a test that flags store selectors that build new arrays. It also opens the Assistant and asks
  it to review the open diagram.
- A diagram with more than one resource group declared `local.common_tags` and
  `var.extra_tags` once per group, which the engine rejects; they are declared once.

## [0.7.0] - 2026-12-18

Safe production changes: each diagram carries its own deploy target and environment,
production is locked against deletes and changed through change windows, with deployed
versions, rollback, dev copies and Promote. Also azurerm 4 with Entra-only storage,
budgets, Log Analytics, a terminal through Bastion, the Deployments page, Copy
Diagnostics and the Rubix loader.

This release is tagged as built: it passes the unit, golden and CI checks, but the
hands-on checks (v0.5 to v0.7, and the live-subscription tests in `examples/real-test/`)
are deferred to the single full test pass in v0.9, with fixes shipped as v0.9 patches.

### Added
- **Rubix loader.** Opening a big diagram (40 resources or more) shows the animated Rubix
  mark over the canvas: the ring's triangles fly in, the cube builds itself, then the
  colours flow round the ring. It fades in only after 250 ms and respects reduced motion.
  For recording, `?showcase=loader` shows it full screen on black (`bg`, `size`,
  `wordmark=0`, `label`, `intro=full|quick|none`; click or R replays it).
- **Demo video recordings.** `make demo-videos` records the demo scenes from the real app
  in demo mode, like `make screenshots`, as 1080p 60 fps MP4s in `build/videos/`: a drawn
  pointer with click ripples and captions in the app's own type. First scenes: Review
  catching a public IP on the HPC login node and fixing it (`review-fix`), and the
  loader outro (`outro`).
- **Pick lists checked against Azure.** Storage redundancy, access tier, account kind,
  minimum TLS, file share tier and protocol, Bastion SKU, firewall tier and threat
  intelligence, load balancer and public IP SKU, disk SKU and key vault tier now come from
  the values Azure and azurerm accept (`make azure-enums`, read from the go-azure-sdk
  packages azurerm 4.81 uses). Each Azure value is offered or skipped with a reason; a test
  fails when an update brings one that isn't. New choices: **Cold** access tier and
  **RA-GZRS** redundancy.
- **Help menu and Copy Diagnostics.** Help › Rubix Documentation, Report a Problem… and
  Copy Diagnostics, which copies versions (Rubix, OS, Terraform, azurerm), connections,
  the newest 10 runs, the last failure's warnings and errors, and the open diagram for a
  bug report. Passwords, SSH keys, scripts and secrets are removed; GUIDs keep their last
  4 characters and emails their domain. Also in Settings › Help. `POST /diagnostics`.
- **Deployments page.** Every Plan, Deploy and Destroy, newest first and grouped by day,
  for the open diagram or all of them: what ran, production in red, the outcome (done,
  failed, cancelled, waiting for review), the plan's `+add ~change −remove`, the version
  kept and who was signed in. Open a run for its resources and full log. rubixd keeps
  every run's record (`history/runs.jsonl`) and the full log of the newest 200;
  `GET /runs` and `GET /runs/{id}/record`.
- **Live-test examples.** `examples/real-test/` has nine small diagrams for proving Rubix on
  a real subscription (and for demos), with a README listing what each proves, its
  approximate hourly cost, what to check and how to run the session, including a
  separate Bastion terminal session. Made by `scripts/real-test/make_examples.py`; CI
  checks every one validates, compiles and passes Review.
- **Terminal through Bastion.** Right-click a deployed Linux VM › *Open terminal*: a
  shell in the dock's Terminal tab, through the diagram's Azure Bastion (Standard or
  Premium with Native client), with no public IP on the VM. rubixd opens
  `az network bastion tunnel` with the connection's own sign-in and speaks SSH with Go's
  SSH client (SSH agent, then unencrypted keys in `~/.ssh`); host keys trusted on first
  use and refused if they change; 30-minute idle timeout. Demo mode has a simulated
  shell. New dependencies: `golang.org/x/crypto/ssh` (already indirect),
  `@xterm/xterm` and `@xterm/addon-fit`.
- **Log Analytics workspaces and diagnostic settings.** A workspace in the diagram
  collects the logs and metrics of every storage account (blob reads, writes, deletes),
  file share, key vault (audit), Azure Firewall, Bastion host and NSG, one
  `azurerm_monitor_diagnostic_setting` each, with no lines on the canvas. Retention
  30–730 days and an optional daily cap; one collecting workspace per diagram.
- **Budgets.** A monthly budget per diagram, set in the cost breakdown (amount, currency,
  alert emails, forecast alert). The top-bar amount turns amber at 80% and red over it;
  Review adds `cost.near-budget`, `cost.over-budget` and `cost.budget-no-alerts`; Deploy
  asks before going over. With an email, Deploy creates an Azure budget with alerts at
  80% and 100% of actual spend: on the diagram's resource group, or on the subscription
  filtered to its resource groups when it has several. Saved as `metadata.budget`.
- **Each diagram says where it deploys.** The top bar shows the diagram's subscription
  and the connection that signs in for it; click to pick a connection and one of the
  subscriptions its identity can see in that tenant. Saved in the `.rbx` file as
  `metadata.target` (tenant, subscription, and its name for display; IDs only), and
  undoable. Plan or Deploy on a diagram without one opens the picker first.
- **Production environments.** Each diagram is development (default), test or
  production, shown next to its name in the top bar (production in red, also on the
  deploy target). A connection can be marked production, making every diagram it deploys
  production. Taking a diagram out of production means typing its name.
- **Protection for live systems.** Production diagrams can't be destroyed (button off,
  and rubixd refuses). Each resource group they create gets an Azure `CanNotDelete`
  lock, so nothing in it can be deleted from anywhere. Editing is never locked. New page:
  *Production and live systems*.
- **Deploys that delete or replace stop first.** When a Deploy's plan deletes or replaces
  anything (a box removed from the canvas, or a change Azure makes by replacing), it stops
  before applying and lists them, data first; confirming deploys again only if the plan
  still matches.
- **Change windows for production.** In production that confirmation is a change window:
  type the diagram's name and release each data-holding resource to lose. One run then
  removes the delete locks, re-plans (it must match), applies with `prevent_destroy` on
  everything not released, and puts the locks back, even if the change fails or is
  cancelled. The diagram stays production throughout.
- **Deployed versions and rollback.** Each successful Deploy that changes the design keeps
  it as a numbered `.rbx` (`deployed/<diagram id>/v0007-<UTC time>.rbx`, with
  `versions.json`; newest 10, *Settings › Deployed versions kept*). The dock's
  **Versions** tab rolls the diagram back to one as an undoable edit, keeping its target
  and environment; Deploy applies it. After a failed Deploy the dock offers **Retry** and
  **Roll back…**. `GET /deployed/{diagram}` and `/deployed/{diagram}/{n}`.
- **Dev copies and Promote.** *File › Make Dev Copy…* saves `<name> (dev)`: same design,
  new ID, development, no target, and `metadata.promotes_to` naming its production
  diagram. Rehearse the change in a dev subscription, then **Dev copy · Promote…** (top
  bar) finds the production file, refuses any other, lists what changes by resource,
  and writes the design into it, keeping production's name, target and environment.
  Promote never deploys: the production diagram is then planned and deployed as usual.
- **Replacements marked as downtime** in the change window and the delete confirmation.
- **State backups and a deploy log.** Before every Destroy and deleting Deploy, the
  Terraform state is copied to `state-backups/` in the data folder (newest 20 per
  diagram, readable only by you), and each one is recorded in `deploy-log.jsonl` (who,
  when, diagram, connection, subscription, what was removed). `GET /deploy-log` lists it.
- `PATCH /connections/{id}` (`{"production": true}`).
- `GET /connections/{id}/subscriptions`: the enabled subscriptions a connection's
  identity sees in its tenant, by name. Demo mode adds two made-up ones.

### Changed
- **Storage access keys off by default (Entra ID only).** Storage accounts get
  `shared_access_key_enabled = false`: data access goes through Entra ID roles (*reads
  from* / *writes to*). *Allow access keys* turns them back on per account. Static
  websites and SMB file shares keep their keys (Review explains: `storage.shared-key-on`,
  `storage.smb-keeps-key`); NFS shares don't. Terraform uses Entra ID for storage
  (`storage_use_azuread`). Existing diagrams' blob accounts switch to keys off on their
  next Deploy: turn *Allow access keys* on first for anything that still uses keys.
- **azurerm 4.** Generated Terraform now targets the azurerm 4 provider (`~> 4.81`), so V1
  starts on the current provider: `accelerated_networking_enabled` and
  `ip_forwarding_enabled` on NICs, `rbac_authorization_enabled` on key vaults,
  `resource_provider_registrations =
  "none"` for providers reading other subscriptions, and file shares and Lustre's Blob
  containers by `storage_account_id` and referred to by `id` (through Azure Resource Manager, which shared-key-off
  storage needs). A diagram first deployed with azurerm 3 is moved to 4 on its next run
  (`terraform init -upgrade`).
- **A connection is an identity in a tenant; its subscription is only a default.** Runs
  sign in to the diagram's subscription instead (`az account show --subscription` for
  browser sign-in, `ARM_SUBSCRIPTION_ID` for every method), and stop unless the live
  identity lands there. The connection used is one in the diagram's tenant: the one it
  remembers, else the one last picked, else the first. None in that tenant: a warning in
  the top bar, and Plan and Deploy stay off.
- Runs no longer rewrite the diagram's target to the selected connection, so leaving the
  wrong connection selected can't deploy into its subscription.
- Live pick lists and the size and quota check ask about the diagram's subscription.
- The Connections page marks the connection the open diagram uses; *Use for deploys* is
  gone (the diagram decides).

### Fixed
- The storage account access tier *Archive* is gone from the list: accounts have no Archive
  tier (only blobs do) and Terraform rejected it. Diagrams that chose it deploy as **Cold**.
  *Cold* also deploys as Cold now, not Cool.

## [0.6.0] - 2026-12-11

Private by default: Azure Bastion in its own subnet, private endpoints and private DNS
zones (drawn as icons with a Private badge), Bastion's NSG rules with service tags, and
the Azure icon pack from Settings.

### Added
- **Private endpoints and private DNS zones.** A storage account's or key vault's
  inspector adds a private endpoint in a chosen subnet in one undoable step: the
  endpoint, the matching `privatelink.*` zone (if the diagram doesn't have it) and the
  zone's link to the subnet's network. Endpoints to services outside the diagram take the
  target's resource ID. Zones aren't drawn; virtual networks list the zones linked to
  them. Validation checks the target, the subresource it offers and the zone's name;
  priced per endpoint. Storage accounts get **Network access › Private only**, and key
  vaults' *Private only* now has endpoints to go with it.
- **Private endpoints drawn like reference architectures:** a small round icon in the
  subnet (name, target and DNS zone on hover), a **Private** lock badge on the service
  (its endpoints and whether public access is off on hover), and a dashed line between
  them only while either is selected, with the endpoint's subnet outlined. The HPC
  template's dataset account is now private only, through an endpoint in a new
  `snet-endpoints` subnet.
- **Azure icon pack from Settings.** *Settings › Icons › Download Azure icons* shows
  Microsoft's terms, then rubixd finds the current pack on Microsoft's icons page (or the
  last known link), downloads it (honouring `HTTPS_PROXY`), keeps only the SVGs Rubix
  draws, and the Azure icon set uses them. **Import from file…** for offline machines,
  **Check for update** and **Remove**. New API: `GET /icons/azure` (pack and SVGs),
  `GET /icons/azure/latest`, `POST /icons/azure/download`, `POST /icons/azure/import`,
  `DELETE /icons/azure`. Icon kinds added for Bastion, private endpoints and DNS zones.
- NSG rules accept service tags (`Internet`, `VirtualNetwork`, `AzureLoadBalancer`,
  `GatewayManager`, `AzureCloud`) as well as address ranges.
- Review: `bas.nsg-rules` (error) when an NSG on `AzureBastionSubnet` lacks a rule Azure
  Bastion requires, with a Fix that adds the missing rules.
- Review: `net.private-without-endpoint` (private-only service nothing can reach),
  `pe.zone-not-linked` and `pe.no-zone`.

### Added
- **Azure Bastion.** Drop it on a virtual network (or use **Add Bastion** in the network's
  inspector) and Rubix adds `AzureBastionSubnet` on the first free /26 with the Bastion in
  it, as one undoable step. SKUs Developer (free, no subnet, in the virtual network),
  Basic, Standard and Premium; the native client on Standard and Premium. Validation keeps
  Azure's rules: the subnet is Bastion's alone and at least a /26, and one Bastion per
  network. Priced as the SKU's hourly charge plus its public IP.
- Dropping or moving a box into `AzureBastionSubnet`, `AzureFirewallSubnet` or
  `AzureFirewallManagementSubnet` snaps back with the reason, and Move to no longer offers
  them; Azure Firewall and Bastion can't be moved out to an ordinary subnet either.

### Changed
- `frontend/public/azure-icons/` is gone: icons come from the pack rubixd keeps.
- *Subnet without an NSG* no longer fires on `AzureBastionSubnet`.

## [0.5.0] - 2026-12-10

Identity and access: managed identities, role assignments and custom roles, Key Vault,
Entra principals and sign-in to VMs, the Access view, a safer Destroy and easier canvas
editing.

### Changed
- **Safer Destroy.** Destroy now shows what it will remove before anything happens: a
  `terraform plan -destroy` preview, one row per diagram box with its parts counted,
  and anything that holds data (storage accounts, disks, shares, Lustre, key vaults and
  their secrets) listed first in red. You confirm by typing the **diagram's name**
  instead of the subscription ID (which every diagram in the subscription shares);
  pasting is blocked. rubixd checks the name, re-plans, and stops without destroying
  anything if the list changed since you reviewed it; then it applies that exact plan.
  The API's destroy now needs `confirm` (the diagram's name) and `expect` (the reviewed
  addresses), and there's a new `destroy_preview` action. `scripts/demo.sh destroy`
  follows the same steps.
- **Selecting on the canvas.** A click selects; a double-click, Enter or Edit opens the
  inspector, which then follows the selection until Esc or ✕. Clicking empty canvas
  closes it and clears the selection. Dragging on empty canvas draws a selection box
  (boxes fully inside it) instead of panning: pan with scroll or two fingers, Space +
  drag or the middle button; zoom with a pinch or ⌘/Ctrl + scroll. Shift/⌘/Ctrl-click
  adds to the selection, ⌘A selects all (or everything in the selected container).
  Several selected boxes get a bar with Move to, Duplicate and Delete (one confirmation),
  and ⌘D / Delete work on all of them. Containers move by their header; their body
  draws a selection box.
- **Connect from anywhere on a box's edge** (or the dot on a container's title), and
  lines float: they leave each box from the side facing the other end.
- **Resizing containers**: wider grab strips on every edge and corner, shown on hover;
  double-click an edge or click ⤡ to fit a container to its contents; dropping a box near
  a container's edge grows it. Boxes snap to the grid.
- **One VM size field.** Size and *Exact Azure size* are replaced by one picker with
  search, family filters (B, D, E, F, H, N), vCPUs, memory, GPUs and price per row, common
  sizes on top, restricted sizes greyed with the reason, and only Spot-capable sizes when
  Spot is on. Same picker for scale sets. The diagram stores the exact Azure size; older
  diagrams open with the size they deploy as, so nothing deployed changes.
- **Drag a box into another container** to move it there (same check as Move to); an
  invalid drop snaps back and says why.
- Inspector fields that apply to one OS show only for it: the SSH key for Linux, the admin
  password vault for Windows.
- A box's badges sit in a small tray under its icon: same-size cells with matched
  glyphs, security first, then identity, and +N past three (hover it for the rest).
- NSGs and route tables aren't boxes on the canvas any more, as in reference
  architectures. A subnet shows them as badges in its header (shield and name, route sign
  and name), a VM with its own NSG shows a shield; click one to open it. Subnets, VMs and
  scale sets attach, share or make them from their inspector; an NSG's or route table's
  inspector shows what it's attached to, and a route table offers *Send all traffic to*
  a firewall. Route lines to a firewall show only for the selected subnet. The IR and
  generated Terraform don't change. Review notes unattached ones (`net.unattached`), and
  rules gain `linked_from()`.
- A box's badges (identity, its own NSG) sit in one row under its icon, the first
  centred on the icon and any others lining up to its left.
- Connection lines read like a reference architecture. Traffic lines are labelled with
  the port they carry (a load balancer's rule such as `tcp/80`, `443` to storage, `445`
  to an SMB share, `2049` to NFS, `988, 1019–1023` to Lustre) and other lines have no
  label. Hover a line to see what it is. Lines are solid and coloured by kind: traffic
  blue, security amber, identity violet, the rest grey (route and grant lines stay
  dashed). **Settings › Line labels** offers connection names or no labels instead.
- Settings no longer says costs use a fixed exchange rate: prices come from Azure's
  price list in your currency, with the fixed rate only as the offline fallback.
- Managed identities aren't boxes on the canvas any more, as in reference architectures.
  A VM, scale set or storage account with an identity shows a small badge (its tooltip
  names the identity), and the inspector's new **Identity** section turns its own
  identity on or off and picks, makes or drops the managed identities it uses. A
  resource group's inspector lists its managed identities; each opens to show what uses
  it and its roles. With the Grants view on, an identity's grants are drawn from the
  boxes that run as it. The IR and generated Terraform don't change.
- The grant count badges on boxes are gone (they were meant to go in #40).

### Added
- **Access view** in the Grants menu: every grant drawn, other lines hidden, boxes that
  aren't part of any grant faded, and resource groups, VNets and subnets kept as faint
  outlines. Answers "who can reach what" at a glance without changing the diagram.
- **Lustre Blob integration.** Connect an Azure Managed Lustre file system to a storage
  account (*imports from and exports to*) and Rubix creates the data and logs containers,
  sets `hsm_setting` (container, logs container, import prefix; under Advanced), and gives
  Azure's HPC Cache Resource Provider Storage Account Contributor and Storage Blob Data
  Contributor on the account, waiting a minute for them to apply. The service is found
  by its app ID with the `azuread` provider, added to `providers.tf` only when a diagram
  uses this. One storage account per file system; container names and the prefix are
  validated.
- Choices from Azure, preflight and the directory search work with every Azure sign-in
  method, not only browser sign-in and service principal secrets:
  - **Federated identity (OIDC):** trades the token file's token, read fresh each time.
  - **Managed identity:** the VM's metadata service, or the endpoint App Service and
    Container Apps provide. Off Azure it says so and falls back as before.
  - **Service principal (certificate):** signs a short-lived assertion with the
    certificate's key (RS256), so no secret is sent.
  - New dependency `software.sslmate.com/src/go-pkcs12` to read PFX certificates
    (Go's own reader can't read modern, AES-encrypted ones).
- **Writes to** connections: a VM or scale set can write to a storage account, file
  share, Lustre file system or key vault. Like *reads from* it carries traffic (same
  port labels and network checks), and with an identity it becomes a role assignment
  that reads and writes: Storage Blob Data Contributor, Storage File Data SMB Share
  Contributor or Key Vault Secrets Officer. Reading and writing the same target grants
  only the writing role. `identity.reads-without-identity`, the Lustre port check and the
  key vault subnet check cover writers too.
- Sign in to VMs with Entra ID. A VM's new **Sign-in** section has **Sign in with Entra
  ID**, which adds Azure's sign-in extension (`AADSSHLoginForLinux` or
  `AADLoginForWindows`) and turns on the VM's own identity, which the extension needs.
  **Who can sign in** grants Virtual Machine User or Administrator Login to Entra users,
  groups and apps, with the directory search.
  - Linux users connect with `az ssh vm`; Windows keeps its generated Key Vault password
    as a break-glass account.
  - Review: `vm.entra-login-no-identity` and `vm.login-role-without-entra` (each with a
    fix), and `vm.entra-login-firewall` when the VM's Azure Firewall doesn't allow the
    sign-in addresses (the fix adds an `entra-sign-in` application rule).
  - New rule functions `granted()`, `firewall_blocks()` and `entra_sign_in_names()`.
- Search your directory when granting roles to Entra users, groups and apps. **Grant
  access › New Entra user, group or app…** now has a search box: type a name, sign-in
  name or mail, or paste an object ID, and pick from the users, groups and apps (managed
  identities included) in the selected connection's Microsoft Entra ID. Picking fills in
  the kind, name and object ID; picking one that's already in the diagram reuses it.
  - Works with browser sign-in and service principal secrets, read-only through Microsoft
    Graph; results are never stored. When it can't search, it says why and the fields can
    still be typed in.
  - Demo mode searches a small made-up directory.
  - Docs: the directory read access the account needs, on the Connections page.
- Entra users, groups and apps in role assignments. **Grant access › New Entra user,
  group or app…** takes the kind, a name and the object ID. Rubix grants roles to it by
  object ID (with its principal type) and never creates or changes it in the directory.
  - Not a box on the canvas: open it from an Access list or its resource group's
    inspector; **Delete from diagram** removes it and its roles.
  - Review: `identity.grant-to-user` notes roles granted to a person directly instead of
    through a group.
  - Access list names open what they name.
- Docs: what a connection's account needs (Contributor plus User Access Administrator, or
  Owner) on the Connections page.
- Windows admin passwords from Key Vault. A Windows VM or scale set has an **Admin password
  vault** (a key vault in the diagram, or **New key vault**). Terraform generates the
  password and keeps it there as `<name>-admin-password`, and the deploying account gets
  Key Vault Secrets Officer on the vault to write it. The password is never in the
  diagram or `main.tf`.
  - Review: `secrets.password-in-diagram` (with a fix) and `kv.password-vault-closed`.
- Key vaults (`security.key_vault`, toolbox › Security), written as `azurerm_key_vault`
  with RBAC authorization only and purge protection on by default.
  - Network access: all networks, selected networks (the subnets of the VMs and scale
    sets that use the vault, plus allowed IP ranges) or private only.
  - *Reads from* a vault grants Key Vault Secrets User; the key vault roles (Secrets
    User/Officer, Crypto User/Officer, Certificate User, Certificates Officer, Reader,
    Administrator) are in the role picker.
  - Validation of vault names (3–24, global), tier, recovery days and IP ranges.
  - Review: `kv.purge-protection-off`, `kv.all-networks` (info),
    `kv.subnet-no-endpoint` (with a fix that adds the service endpoint). New rule
    function `parent()`.
  - Listed in cost estimates as billed by use.
  - main.tf gains `data "azurerm_client_config" "current"` when a diagram has a vault.
- A disk encrypted with a secret from a key vault in the diagram now points at that
  vault (`source_vault_id`) instead of leaving a TODO.
- Custom roles (`identity.role_definition`, written as `azurerm_role_definition`).
  - Defined in a resource group's inspector (**Custom roles › New custom role**), not
    drawn on the canvas; schema types can now be `off_canvas`. A custom role has
    actions, data actions, exceptions (one per line, new `lines` field kind) and where
    it can be granted: its resource group, or the whole subscription
    (`data "azurerm_subscription" "current"` is added when needed).
  - Granted like a built-in role, from a *Custom* group in the role picker
    (`has_role` edges with `role_definition` in their properties; assignments use
    `role_definition_id`). A custom role's inspector lists who holds it and can delete
    it with its grants.
  - Validation: Azure's permission form, at least one action, names unique and not a
    built-in role's, grants only where the role can be granted. Review:
    `identity.broad-custom-role`.
- Enum fields show their placeholder as the unset choice (*Its resource group*, *Off*)
  instead of *Default*.
- Role assignments.
  - Grant a built-in role to a managed identity, or to a VM, scale set or storage
    account's system-assigned identity, on a resource group, storage account, file
    share, Lustre file system, VM, scale set, managed identity or virtual network.
    Stored as `has_role` edges with the role in their properties; written as
    `azurerm_role_assignment`.
  - The inspector shows grants from both ends: **Access** on what's granted (who has
    which role here, **Grant access**) and **Roles** on the principal (what it can
    reach, **Add role**). Roles come from a catalog in the schema (`roles`), grouped as
    data access, manage and broad.
  - *Reads from* is now a real grant: Storage Blob Data Reader on a storage account,
    Storage File Data SMB Share Reader on an SMB share, to the reader's system-assigned
    identity or else the managed identities it uses. Shown locked in the lists.
  - The canvas can draw grants as dashed violet lines labelled with the roles. They're
    hidden by default; **Grants** in the top bar shows the selected box's or all of them.
  - Review: `identity.privileged-role` (Owner, Contributor or User Access
    Administrator on a workload), `identity.reads-without-identity` (with a fix),
    and an error with a fix when a resource holds a role without a system-assigned
    identity (`identity.no-identity`). Rule functions `roles()` and `has_identity()`.
  - The web tier template has a managed identity, `id-web`, used by both web servers,
    which read the assets account through it.
- Managed identities.
  - **Managed identity** (new toolbox category *Identity*): a user-assigned identity in a
    resource group, written as `azurerm_user_assigned_identity`. Free.
  - VMs, scale sets and storage accounts connect to the identities they run as (*uses
    identity*, new relationship `uses_identity`); one resource can use several.
  - **System-assigned identity** is now on storage accounts too, as well as VMs and scale
    sets. A resource can have both kinds; the compiler writes the matching `identity`
    block (`SystemAssigned`, `UserAssigned` or both, with `identity_ids`) and creates
    the identity first.
  - `identity_type: user_assigned` from older diagrams needs a *uses identity*
    connection. Before, it wrote an empty `identity_ids` list.

### Fixed
- A Windows VM or scale set made in the editor no longer deploys with an empty admin
  password; it needs a password vault instead (it was asked for an SSH key it couldn't use).
- Hovering a badge no longer fills its cell, which looked like a second tray; the
  glyph glows instead, and keyboard focus shows a thin ring.
- In a browser, **Save As** only asked for a name and downloaded the file. Chrome and
  Edge now show the system save dialog so you pick where it goes, **Open** uses the open
  dialog, and **Save** writes back to the file you picked. The open picker also accepts
  `.rbx` files, not only `.json`.

## [0.4.0] - 2026-12-06

### Added
- Licence: Rubix is now open source under the AGPL-3.0 (`LICENSE`).
- Choices from Azure.
  - **Exact Azure size**, the disk type fields and **Region** now list what the
    connection's subscription can use in the resource's region. Each size shows its
    vCPUs, memory, GPUs and hourly price. Sizes the subscription can't use show the
    reason.
  - Without a usable connection, sizes come from Azure's public price list; in demo mode,
    from a built-in list.
  - Each list says where it came from. Lists are cached for a day, and the last list is
    used if Azure can't be reached.
  - New endpoint `GET /options/{field}`; `RUBIX_ARM_URL` picks another Azure cloud.
- Preflight: Plan and Deploy check VM sizes and vCPU quota before Terraform runs (new step
  **Check VM sizes & quota**).
  - A size that isn't offered in its region or zone, or that the subscription can't use,
    stops Deploy and is a warning on Plan.
  - Quota that may run out is a warning.
  - Review shows the same findings as you edit (`preflight.size`, `preflight.quota`), so
    they appear before you click Plan. New endpoint `POST /preflight`.
  - Read-only. It works with browser sign-in and service principal secrets; other
    connections skip it.
- Existing virtual networks: peer a spoke with your organisation's hub without managing
  the hub.
  - Add **Existing virtual network** from the toolbox and give it the hub's Azure
    resource ID and address space. Rubix reads the hub with a data block, through a
    provider for its subscription, and never creates, changes or destroys it.
  - Peering is **spoke side only** (default), **both sides**, or **managed elsewhere**.
    With spoke side only, the inspector copies a request for the platform team: the
    values for their ticket, plus the Terraform and CLI for their side.
  - Review warns `net.hub-side-pending` until the hub side exists, and the network model
    treats the peering as not connected until then.
  - Routes to the hub firewall's address are followed into the hub.
  - Gateway transit (`use_remote_gateways`) is an option.
  - New endpoint `POST /handoff`; user guide page "Connecting to your organisation's
    hub".
- Asymmetric routing warning (`net.asymmetric-routing`): a VM or scale set that the internet
  reaches on its public IP or a public load balancer, while its `0.0.0.0/0` route sends
  traffic through a firewall or appliance (or `None`), gets a warning, because the replies
  leave a different way and are dropped. Firewall DNAT isn't affected. Rule function
  `asymmetric(resource)`.
- `make price-check`: prices one of every resource variant Rubix knows (VMs, a Spot scale
  set, each disk family, load balancers, NAT gateway, each firewall tier, premium file
  share, each Lustre tier) against Azure's live price list, and for anything not fully
  priced prints what the price list has for that service, so a wrong or renamed meter
  can be fixed. Reads the public price list only; nothing is deployed.
- Azure Managed Lustre: a new Storage resource in a subnet, with its throughput tier (40,
  125, 250 or 500 MB/s per TiB), capacity checked against the tier's minimum and step, the
  zone and the weekly maintenance window. VMs and scale sets that mount it connect with
  *reads from*. The compiler writes `azurerm_managed_lustre_file_system`. The network
  model treats it as a host in its subnet, and new rules warn when Lustre traffic (TCP 988
  and 1019-1023) is blocked between a client and the file system, when its subnet is
  smaller than a /24, and (info) when it's larger than the tier's standard maximum. Rule
  function `subnet_bits(resource)`. The estimate prices capacity × the tier's price.
- VM scale sets: a new Compute resource for pools of identical VMs (HPC compute, Spot).
  Same size, image, key and disk settings as a VM, plus the instance count (0 for a pool
  a scheduler grows) and **Spot** with its eviction policy and price limit. The compiler
  writes a Linux or Windows scale set with manual upgrades and no overprovisioning, the
  NSG on its network interface and the backend pools of load balancers that route to it.
  The network model treats a scale set as one VM standing for its instances, the SSH,
  RDP, default outbound and missing-NSG rules cover it, and the estimate prices
  instances × (VM + OS disk), at the Spot price for Spot pools. Instances can't have
  public IPs.
- Internal load balancers: turn on **Internal** and the load balancer gets a private
  frontend in its subnet (any free address, or a fixed **Private IP address**) instead of a
  public IP. The network model routes VMs to it like any private address (directly, over
  peering or through a firewall), passes the client's address on to the backends' NSGs,
  and never counts it as internet exposure. A load balancer whose backends are in another
  VNet is an error. The canvas shows *internal · address · tcp/port* or *public ·
  tcp/port*, and the estimate leaves out the public IP for internal ones.
- Azure Firewall: a new Networking resource in a subnet named `AzureFirewallSubnet`
  (Basic, Standard or Premium; Basic gets its management subnet and IP). Rules are edited
  in the inspector: network (protocol, addresses, ports), application (HTTP(S) to domain
  names) and DNAT (a public port to a VM's fixed address and port). The compiler writes
  the public IP, a firewall policy (threat intelligence alert and deny by default), the
  firewall and a rule collection group. Route tables can name the firewall as the next
  hop and Terraform fills in its address. The network model applies the firewall's rules
  (deny by default), sends internet traffic out through its public IP, and treats DNAT
  rules open to every address as ways in from the internet, so the SSH and RDP rules see
  them and their Fix removes the DNAT rule. Validation checks the subnet's name, size and
  that nothing else (and no NSG) is in it. New rules `fw.allow-all`, `fw.threat-intel-off`
  (with a Fix) and `fw.basic-throughput`; the subnet NSG and naming rules skip the
  subnets Azure names itself. The cost estimate prices the firewall by tier.
- Docs: an Architecture page (the two processes, each component and package, the API,
  Mermaid diagrams of editing, compiling and deploying, the security model, where to add
  things) and a Design system page (colour, glass, type, shape, motion, icon categories and
  status colours, with live samples in both themes).
- Live cost estimates: the top bar shows the diagram's monthly cost from Azure's public
  retail price list, in CAD or USD, updated as you edit; click it for a breakdown per
  resource (VM size and OS, OS disk tier, public IPs, disk tiers, load balancer, premium
  file shares; storage billed by use is listed but not counted). Prices are cached for a
  week and used offline; `RUBIX_NO_PRICE_LOOKUP=1` keeps rubixd off the network and
  `RUBIX_PRICE_URL` points it at a mirror. Backed by `POST /cost`. New user guide page:
  Cost estimates.
- NSGs on subnets: connect a subnet to an NSG (right-click › Connect to, or from the NSG).
  The compiler emits the subnet association; the network model checks the subnet's NSG
  and the VM's in Azure's order (inbound subnet first, outbound VM first) and both must
  allow the traffic, including between VMs in the same subnet; a subnet NSG also opens a
  Standard public IP. New rule `net.subnet-no-nsg` (warning); `vm.no-nsg` counts the
  subnet's NSG; rule function `protected(resource)`; two NSGs on one subnet are an error.
- NAT gateways: a new Networking resource with a fixed Standard public IP. Connect a
  subnet to it (*sends outbound traffic through*) and the compiler emits the NAT gateway,
  its public IP and the subnet association. The network model sends a VM's internet
  traffic through its subnet's NAT gateway ahead of the VM's own public IP; two NAT
  gateways on a subnet, or a Basic public IP or load balancer in a NAT gateway's subnet,
  are errors with a Fix. New rule `net.default-outbound` (warning): a VM with no NAT
  gateway or public IP relies on default outbound access, which virtual networks created
  after March 31, 2026 don't have. Rule function `egress(resource)`. The cost estimate
  prices NAT gateways (hourly charge plus public IP).
- VNet peering: connect two virtual networks (*peered with*; either direction, one
  connection peers both ways). The compiler writes a peering on each VNet after both
  exist, so hub-and-spoke rings work. The network model adds `VNetPeering` routes and
  widens the `VirtualNetwork` tag to peered VNets, and peering isn't transitive: two
  spokes of one hub can't reach each other, and Review says why. Peered VNets with
  overlapping address spaces, a VNet peered with itself and a second connection between
  the same pair are errors. The editor's schema marks relationships as `symmetric`. The
  Architecture and Design system pages cover NAT gateways and peering.
- Route tables: a new Networking resource with user routes (destination, next hop:
  virtual appliance, internet, virtual network or drop). Subnets connect to one (*uses
  routes from*); the compiler writes the route table and the subnet associations. VMs get
  a fixed **private IP** and **IP forwarding** (advanced fields) so they can act as a
  firewall or router. The network model applies user routes over Azure's (same range
  replaces), follows traffic through appliance VMs (their NSGs, IP forwarding, the
  original source kept) and through peerings, and reports routing loops and next hops it
  can't follow; `0.0.0.0/0` through an appliance or to `None` decides how a VM reaches the
  internet. New rule `net.appliance-no-forwarding` (warning, with a Fix); two route tables
  on a subnet are an error; rule functions `next_hop(resource)` and new `egress()` values.
  A fixed private IP must be a usable address in the VM's subnet and not used twice.

### Fixed
- Cost estimates for load balancers, NAT gateways and Azure Managed Lustre (found with
  `make price-check`).
  - Load balancer and NAT gateway prices are listed under the region `Global` (or
    `US Gov`), not the resource's region, so they showed *no price*.
  - Managed Lustre is under the Storage service (SKU `AMLFS-Durable-Premium-<tier>`,
    per GiB-hour), not a service of its own.
- Standard load balancers were priced at 0: the price list also has a free
  "… Rules - Free" meter, and the cheapest match was taken. Free meters are skipped now.
- The price list throttles bursts of questions. Rubix now retries throttled (429) and
  failed (5xx) answers, waiting as Azure asks (`Retry-After`) or 1, 2, 4, 8 seconds. When
  it still can't get a price, the estimate says why, for example *price list can't be
  reached (price list answered 429 Too Many Requests)*.
- `make price-check` tests a Standard SSD disk (it tested Premium twice).
- `make price-check` now searches every region when the resource's region has nothing,
  and shows each price's region.
- Plan said every box was *queued* and the dock showed *0/30*. Boxes now say what the plan
  will do to them (*will create*, *will change*, *will be destroyed*, *will be replaced*)
  and the dock counts them (*3 to create · 1 to change · 0 to destroy*).
- **Connect to** was greyed out on boxes that only end connections (an NSG, a storage
  account). It now lists connections in both directions, such as *snet-web · protected by
  this* on an NSG.
- A line dropped inside a subnet went to a VM whose connection dot was close by. The box
  under the pointer wins now, and containers the line can end on light up while you drag.
- When a container grew, it could end up on top of a neighbour (a VNet over an NSG beside
  it in the resource group). Anything it would cover now moves right or down, whichever
  is shorter, pushing further boxes along if needed, and the parent grows to fit.
- `fw.allow-all` only caught rules with protocol *any*. It now also catches TCP or UDP
  rules (TCP is the editor's default) on every port: `*`, blank, `1-65535` or
  `0-65535`.
- Double-clicking a box (or **Edit…**) while the Review panel was open didn't bring the
  inspector back.
- Toolbox icons sat off-centre in their tiles.
- The hub hand-off said `<spoke subscription ID>` for a diagram not yet deployed. It now
  uses the selected connection's subscription, and a scope written as
  `/subscriptions/<id>` gives a clean ID.
- A Spot scale set on a t-shirt size (burstable B-series, which Azure doesn't sell as
  Spot) failed at deploy time and had no price. It's now an error in Review
  (`compute.spot-burstable`) with a fix that switches it to Standard_D2s_v5.

### Changed
- The HPC template is now called **HPC cluster (Slurm)** (was "Slurm-style"). Slurm is
  written as SchedMD writes it today, not as the old acronym SLURM.
- Lines have arrowheads pointing the way the connection reads; peering has one at each
  end.
- A route table has a dotted line to each Azure Firewall its routes send traffic to,
  labelled with the ranges, and **Connect to** on a route table offers *Send all traffic
  (0.0.0.0/0) to afw-…*, which adds or repoints its default route.
- New VM scale sets start on Standard_D2s_v5 (**Exact Azure size**), which can run as
  Spot. The schema's new `override_defaults` carries it.
- Lustre capacity's arrows move in the tier's steps (4 TiB at 500 MB/s, 48 TiB at 40), and
  changing the tier moves the capacity onto the nearest size the new tier allows. Number
  fields can now have a `step`, and `steps_by` ranges that depend on another field.
- **Copy request for the platform team** shows *✓ Copied* for a moment.
- `docs/demo.md` (Run from source) is rewritten for what the app does now.
- Docs site: the Rubix logo heads the home page, and the header and browser tab use the
  logo mark (cut from the app icon).
- Peerings now allow forwarded traffic (`allow_forwarded_traffic = true`), so a firewall
  in a hub can route spoke to spoke; NSGs still decide what gets through.
- The docs workflow publishes to GitHub Pages only when the repo is public, so pushes
  to master no longer fail while it is private. Builds still run on every docs change.
- Templates follow Azure's guidance of an NSG on every subnet: the HPC template's
  `nsg-mgmt` now protects `snet-mgmt` (instead of only the login VM) and a new
  `nsg-compute` protects `snet-compute`; the web tier's `nsg-app` protects `snet-app`;
  the network starter gets `nsg-default`. CI's Checkov exception for subnets without an
  NSG is removed.
- The HPC and web tier templates get a NAT gateway (`nat-hpc` for both HPC subnets,
  `nat-web` for `snet-app`), so their VMs keep reaching package mirrors and updates in
  new virtual networks.
- The network model's egress reasons read *it leaves through …* instead of
  *it leaves by leaves through …*.

## [0.3.0] - 2026-12-03

### Added
- Rule engine (`backend/rules`): rules are CEL expressions in YAML rule packs, checked
  on every edit and shown in Review. Rubix's own rules are a pack in the same format:
  SSH or RDP reachable from the internet (errors, with a Fix that narrows the NSG rule to
  the VM's network), a public IP on a VM, anonymous blob access (warnings, with Fixes),
  a VM without an NSG and names without Azure's usual prefix (information). Review also
  lists every port the internet can reach, with the path. Rules can call the network
  model (`reachable`, `exposed`) and read connections (`has_edge`, `linked`); a cost limit
  stops runaway expressions, and a rule that fails shows as a warning instead of
  stopping Review. Packs with mistakes are refused with the rule and position. New page:
  Writing rules. Adds the backend's first dependency, cel-go.
- CI runs tflint (with the azurerm ruleset) and Checkov over the Terraform generated for
  every template and the golden diagram. Accepted Checkov findings are listed in
  `.checkov.yaml`, each with its reason and the release that removes it; anything else
  fails the build. New developer page: Testing.
- Network model (`backend/netmodel`): works out from the diagram what Azure would do with
  traffic: whether A can reach B on a port (with the path and the NSG rule that decides
  it), what the internet can reach, effective rules and routes, and how each VM reaches
  the internet. Covers NIC NSGs with Azure's default rules and service tags, system
  routes, public IPs (Standard closed without an NSG, Basic open) and public load
  balancers. Each shipped template has connectivity tests. New developer page: Network
  model.
- Network checks while editing, also enforced by the compiler: subnet outside its VNet,
  overlapping subnets, more than one NSG on a VM, NSG rules with the same priority or a
  priority outside 100–4096.
- Review: a shield badge in the top bar counts errors and warnings as you edit (green
  check when clean) and opens the Review panel in the inspector's place. Findings are
  grouped by severity and Well-Architected pillar, with hints, network paths, the rule
  that found them and, where Rubix knows it, a Fix you can undo. Click one to zoom to its
  box; boxes with problems get a marker. Plan and Deploy open the panel instead of
  starting while there are errors. Export saves the review as Markdown. Backed by
  `POST /review`, which also returns the issues `POST /validate` does, so each edit is
  checked with one request. Network checks appear under their own rule names
  (`net.subnet-overlap`, `net.subnet-outside-vnet`, `net.one-nsg`, `net.rule-priority`)
  with hints, and a VM with two NSGs gets a one-click Fix that keeps the first.
  New user guide page: Review.

### Changed
- The HPC and web-tier templates use Azure's naming convention (`vm-login`,
  `vm-slurm-ctl`, `vm-compute-1`…, `share-scratch`, `vm-web-1`…), so they pass Rubix's own
  naming rule.
- `.rbx` files are written in one canonical form: fixed key order for the diagram,
  metadata, resources and connections, sorted keys elsewhere, whole-pixel positions and no
  empty values. The same diagram always saves to the same text, so git diffs show only
  what changed. Older files open as before and are rewritten in this form on the next save.
- Safer defaults in the generated Terraform, found by the new scan: the storage account
  behind a file share now requires TLS 1.2 and blocks anonymous blob access (like other
  storage accounts already did), and managed disks have public network access turned off.
- NSG rules need an address (`cidr`); an empty one was accepted and emitted as an empty
  prefix. Use `0.0.0.0/0` for any address. The compiler now writes NSG rules through the
  network model's `CustomRules`, so what is checked is what is deployed (generated
  Terraform unchanged for every template).
- The compiler writes `main.tf` in dependency order, worked out by a new resource graph
  (`backend/graph`): every resource comes after its container, its structural edges and
  whatever its code references. Ties go by type, then name, so the same diagram always
  gives the same file. Each resource type now declares its dependencies next to the code
  that emits it, instead of a fixed list. Visible change: a load balancer is now written
  after the VMs it routes to.

### Fixed
- Resources that need each other (a VNet that belongs to itself, two containers inside
  each other) are reported on each resource in the loop, and stop the compile with a
  message naming the loop. Before, a VNet that belonged to itself crashed the backend.

## [0.2.0] - 2026-12-02

### Added
- `.rbx` files get the Rubix document icon on macOS and Windows, and double-clicking one (or
  Open With, or dropping it on the Dock icon) opens it in Rubix; a running Rubix takes the
  file instead of starting a second copy. The icon artwork and the script that draws it
  are in `frontend/build/file-icons/` (dark page in use; a light variant is kept there too).
- Files: File › New, Open…, Open Recent, Save, Save As… and Save as Template…, saving
  `.rbx` files (the diagram with its layout, as JSON). The desktop app has a native menu; a browser
  gets a File menu in the top bar. Unsaved changes show as a dot in the top bar and the
  window title, and Rubix asks before closing, opening or starting over on top of them.
- Autosave: unsaved work is copied every few seconds; after a crash Rubix offers to
  restore it.
- My templates: save any diagram as a template (name, description, tags); the start screen
  lists them with rename, export and delete, plus Import…. The start screen also gains
  Blank diagram, Open… and Recent.
- Documentation site (MkDocs Material) at https://c-demone.github.io/rubix/: home, install
  (downloads, checksums, first launch per OS, requirements), quickstart, connections and
  editing, plus the developer pages. `mkdocs build --strict` runs on every PR that touches
  the docs; `master` publishes to GitHub Pages. `make docs` previews it locally.
- Toolbox: "+" in the top bar or ⌘K / Ctrl+K opens a panel of every resource type by
  category, with search. Drag an item onto the canvas (the containers it may go in light
  up; it lands in the innermost one under the pointer), or click it / press Enter to add
  it to the selected container. New resources start valid: sensible defaults from the
  schema, a free name, and for VNets and subnets an address range that doesn't overlap.
- Drag from one box to another to connect them. Boxes the line may connect to glow and the
  rest fade; only allowed connections are made, in whichever direction is valid. Click a
  line and press Delete to remove it. All undoable.
- Right-click menu on a box: Edit, Duplicate, Connect to…, Move to…, Delete. Connect and
  Move list only what the schema allows; moving swaps the structural edge and grows the
  new container, pushing its neighbours aside. Shortcuts: ⌘D / Ctrl+D duplicate,
  Delete or Backspace delete, Shift+F10 or the menu key open the menu. All undoable.
- Inspector: select (or double-click) a box to edit it in a form built from the editor
  schema. Advanced fields are folded away; NSG rules get their own editor with port
  ranges and a warning for rules open to the internet; connections can be removed.
  Every change is one undo step (typing merges), and problems show next to the field
  as you type.
- `GET /schema` (resource types, editable fields, allowed relationships) and
  `POST /validate` (problems located on a resource or edge field).
- Undo and redo on the Design canvas: toolbar buttons and ⌘Z / ⇧⌘Z (Ctrl+Z / Ctrl+Y).
  A whole drag is one step, and every later edit (inspector, delete, connect) goes
  through the same stack.
- Frontend unit tests with Vitest (`npm test`), run in CI and `make test`.
- Connections page: list of connections with a live status (signed in, ready, sign-in
  needed, error), Add connection form generated from `GET /auth/methods` (browser sign-in
  recommended, client secret marked discouraged), Sign in, Test and Delete. Secret fields are
  posted once to rubixd and kept in the OS keychain; the app never stores them.
- `POST /connections/{id}/test`: read-only check that reports who a connection acts as, or
  why it cannot be used. Azure sign-in refreshes its token to catch an expired session and
  never prints the token.
- Top bar: connection picker shows the status of the selected connection and links to
  the Connections page.
- Settings › Deploy: SSH public key, prefilled on first launch from `~/.ssh/id_ed25519.pub`
  (then `id_ecdsa.pub`, `id_rsa.pub`). New endpoint `GET /ssh/default-key`; only `.pub` files are read.
- Settings › Currency: CAD (default) or USD for every cost in the app.

### Changed
- Diagrams are read and written through a `DiagramStore` interface: on the desktop the
  Electron main process does it (only to files you picked or opened); a plain browser uses
  downloads and local storage. Rubix Server (v3) will add an API-backed store.
- Edit › Undo and Redo are in the desktop menu and undo diagram edits (or typing, in a text
  field outside the inspector).
- CI runs the backend suite on Windows too, including a real Credential Manager round
  trip. Golden files and templates keep LF line endings on every checkout.
- `protected_by` and `reads_from` must start at a VM. The compiler only attaches an NSG to a
  VM's network interface, so an NSG "protecting" anything else was accepted but did nothing.
- The editor schema says which containers each resource type may sit in (`parents`), and
  gives each type a name prefix and default properties for new resources.
- SSH public keys are set per connection on the Connections page. Settings › Deploy now
  points there; an existing key is copied to connections that have none.
- A missing Azure CLI is reported with an install link instead of an `exec` error.
- Deploys pass the SSH key to Terraform as `TF_VAR_admin_ssh_public_key`, so the HPC and
  web-tier templates deploy for real. A missing key fails the compile step with a pointer to
  Settings; an invalid key is refused before the run starts.
- `compiler.Result` gains `Inputs`, the Terraform variables a deploy must supply.
- Templates carry `approx_monthly_usd` (a number) instead of the `approx_cost` string.
- `docs/demo.md` points at `master`.

### Security
- Frontend dev dependencies updated (`npm audit fix`, Vitest 5): clears the critical and
  high advisories in Vite, Vitest, cross-spawn, PostCSS and others. The shipped app has no
  known advisories (`npm audit --omit=dev`); what remains is inside electron-builder's
  build-time file globbing.

### Fixed
- macOS: the app opened from the `.dmg` was reported as "damaged" and macOS offered to
  move it to the Trash, because it had no signature at all. It's now ad-hoc signed, so
  macOS treats it as an app from an unidentified developer (**Open Anyway** in Privacy &
  Security), and the release fails if the signature doesn't verify. The install page has
  the first-launch steps for current macOS. Signing with an Apple Developer certificate
  and notarization are planned for v1.3.
- The built docs site (`site/`) was committed by mistake; it's removed and ignored.
- Quitting and then choosing Cancel at a prompt no longer leaves the backend stopped
  (rubixd now stops on `will-quit`).
- Windows: connection secrets are stored in Windows Credential Manager. Before, the Windows
  build had no keychain and rubixd only started in demo mode, so a real subscription
  couldn't be used. Secrets larger than one credential (a base64 PFX certificate) are
  split across several entries.
- Demo deploys of templates with Linux VMs stopped at compile asking for an SSH key. The
  demo connection now supplies a throwaway public key (nothing is created), and a missing
  key on a real connection points at the Connections page instead of Settings.
- NSG rules now honour `from_port`: a rule for ports 8000–8100 compiled to port 8100 only.
- The top-bar connection picker shows the selected connection's real status at startup
  instead of "not checked" until the Connections page is opened.

## [0.1.0] - first tagged release

### Added
- Glass app shell: icon rail with the Rubix mark and a sliding highlight, top bar
  with tenant status and a light/dark toggle, glass panels over the existing palette.
- Costs page (sample data until the cost backend lands).
- Release workflow: tag `v*` to build installers for macOS, Windows and Linux.
- `rubixd --version`, set at build time.
- Auth with per-connection isolation and the OS keychain; Azure, AWS and GCP methods.
- Azure compiler (resource group, VNet, subnets, NSGs, load balancer, VMs, disks,
  storage accounts, file shares) with golden and reference tests.
- Deploy pipeline with Terraform progress events, secret redaction, cancel and SSE.
- Electron shell, React Flow canvas with Azure icons, deploy dock, templates,
  demo mode.

### Fixed
- CI: `terraform validate` job wrote an invalid one-line `providers.tf`.
- Compiler: `ssh_key` was wrapped in `file()`; key text is now inlined and anything
  else uses `var.admin_ssh_public_key`.
- Compiler: a resource group without its own region got `location = ""`; it now
  falls back to the diagram region like every other resource.
