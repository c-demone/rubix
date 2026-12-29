# Running from source

This page is for building Rubix from the repository and trying it out. To learn the app
itself, start with the [Quickstart](quickstart.md).

## One-time setup

macOS (with [Homebrew](https://brew.sh)):

```sh
brew install go node opentofu azure-cli jq
git clone https://github.com/c-demone/rubix && cd rubix
make backend                      # builds bin/rubixd
cd frontend && npm ci && cd ..
```

On Linux, install the same tools with your package manager. OpenTofu (or Terraform 1.11 or
later, see [the engine](install.md#the-engine-opentofu-or-terraform)) and the Azure CLI are
only needed for real plans and deploys; demo mode uses neither.

## Open the app

```sh
make app             # builds rubixd and Rubix, then opens it (macOS: Rubix.app)
```

For work on the UI, with hot reload:

```sh
cd frontend && npm run app:dev
```

The splash screen shows while Electron starts `rubixd` and waits for it to be ready.
Everything in the app talks to it: templates, the toolbox, the inspector, Review, cost
estimates, connections and sign-in, saving and opening diagrams, and Plan, Deploy and
Destroy.

## Try it without Azure: demo mode

In the app, choose **or try a demo** in the top bar (shown until you add a connection), **Settings › General ›
Demo mode**, or **Help › Restart in Demo Mode**. Rubix restarts with a simulated backend, and stays in demo mode until
you close it or leave it the same way. It keeps its own connections, runs and versions (the `demo` folder in Rubix's
data folder), apart from your real ones. `rubixd --demo` does the same from a terminal.

Click the target in the top bar, pick **Demo (simulated)** and one of its made-up
subscriptions, then click **Plan**, then **Deploy**.
Demo runs need no account, no sign-in and no OpenTofu: rubixd compiles the diagram as
usual, then replays realistic deploy events from the generated `main.tf`. Nothing is
created anywhere.

Things worth trying:

**Designing**

- Pick a template on the start screen and switch between **Toy** and **Map**.
- Ask the **Assistant** (the sparkle in the rail) to *build a small web app*, and accept its proposal.
- Drag on empty canvas to select several boxes, then drag them into another subnet.
- Drop **Azure Bastion** on a virtual network: `AzureBastionSubnet` appears with it.
- A storage account's inspector › **Private endpoints** › **Add** makes the endpoint, its
  DNS zone and the zone's link in one step.
- Open a big diagram (40 resources or more) to see the Rubix loader.

**Checking**

- Give a VM a managed identity and draw *reads from* to a storage account, then open
  **View › Access** to see who can reach what.
- Right-click a VM › **Check connectivity…**, then change an NSG rule and watch the answer change.
- Turn on **Sign in with Entra ID** on a VM and add a person from the directory picker
  (a demo directory stands in for Entra).
- Set a monthly **budget** in the cost breakdown and watch the top-bar amount.

**Deploying**

- Deploy, then open **Costs**: made-up billing beside the estimate, and marked as made up.
- Deploy, then **Destroy**: the preview lists what goes, data first, and you confirm
  with the diagram's name.
- Set the diagram to **production** (the Destroy button goes off), delete a box and **Deploy**: the
  change window asks for the diagram's name and which data to release.
- **File › Make Dev Copy…**, change something, then **Dev copy · Promote…** back into the
  production diagram.
- Deploy twice with a change in between, then roll back from the dock's **Versions** tab.
- Right-click a deployed Linux VM › **Open terminal** (a simulated shell in demo mode).
- **Deployments** in the rail lists every run; **Help › Copy Diagnostics** for bug reports.

To run the backend on its own in demo mode, for the browser build of the UI
(`cd frontend && npm run dev`):

```sh
make demo
```

## Plan against your own subscription

1. **Connections** › add an Azure connection with your tenant and subscription IDs
   (`az account show`) and sign in. See [Connections](connections.md).
2. Open the **Network starter** template: a resource group, a virtual network and a
   subnet, all free.
3. Pick the connection and click **Plan**. Planning is read-only and costs nothing: the
   canvas shows what each box *will create*, *will change* or *will be destroyed*, and the
   dock counts them.
4. **Deploy** creates it; **Destroy** removes it. Destroy first lists what it would
   remove, then you type the diagram's name to confirm.

Templates with Linux VMs use the SSH public key set on the connection (**SSH key** on its
card). Rubix fills it from `~/.ssh/id_ed25519.pub` (then `id_ecdsa.pub`, then
`id_rsa.pub`) when the connection is added; only `.pub` files are read. With no key set,
the run stops at the compile step and says where to add one. The Demo connection supplies
a throwaway key.

Costs come from Azure's public price list, in the currency chosen in **Settings** (see
[Costs](costs.md)).

### From the command line

`scripts/demo.sh` does the same as steps 1-4 without the UI: it starts rubixd, signs you
in through the browser, compiles `docs/examples/rg-only.ir.json` (a resource group, VNet
and subnet) and prints the event stream the dock shows.

```sh
TENANT=<tenant id> SUB=<subscription id> scripts/demo.sh plan
TENANT=<tenant id> SUB=<subscription id> scripts/demo.sh apply
TENANT=<tenant id> SUB=<subscription id> scripts/demo.sh destroy
```

## Checks you can run

```sh
make test            # every Go and frontend test
make smoke           # opens the app in Chrome and works through it (needs: pip install playwright)
make price-check     # prices one of every resource variant against Azure's live price list
make docs-build      # builds this site strictly, as CI does
```

`make price-check` reads the public price list only; nothing is deployed. It lists
anything it couldn't price and what the price list has for that service, so a renamed
meter can be fixed. Use `ARGS="-region eastus -currency USD"` for another region or
currency.

### Offline Terraform checks

CI runs `validate` and `test` (with `mock_provider "azurerm"`) on every shipped template,
with both OpenTofu and Terraform 1.11, see `backend/templates/tftest`. To run it yourself
(`tofu`, or `terraform`):

```sh
export TF_VAR_admin_ssh_public_key="$(cat ~/.ssh/id_ed25519.pub)"   # templates with Linux VMs need it
out=$(mktemp -d); (cd backend && RUBIX_EMIT_DIR=$out go test ./templates -run TestEmit)
for d in $out/*/; do cp -r backend/templates/tftest $d/tests; (cd $d && tofu init -backend=false && tofu test); done
```

## Provider versions and lock files

Engine and provider versions live in `backend/versions/versions.go`. After changing one:

```sh
make lockfiles   # needs network, with tofu and terraform installed (a missing one is skipped)
make golden
```

`make lockfiles` writes `backend/versions/locks/{tofu,terraform}.terraform.lock.hcl` with
hashes for every platform; CI checks each engine inits read-only against its lock file.
Without both engines locally, run the **lockfiles** workflow from GitHub Actions and
commit the files from its artifact.

## Docs diagrams

The diagrams in these docs are SVGs drawn by `scripts/docs-diagrams/make.py` (plain
Python, no dependencies), each in a light and a dark version that follow the reader's
colour scheme. To change one, edit its function there and run:

```sh
make diagrams
```

A page shows a diagram as a pair of images:

```markdown
![What it shows](assets/diagrams/state-light.svg#only-light)
![What it shows](assets/diagrams/state-dark.svg#only-dark)
```

CI redraws them and fails if the committed SVGs are out of date.

## Docs screenshots

The screenshots in these docs are taken by a script, in demo mode, so they can be
retaken whenever the UI changes:

```sh
pip install playwright pillow && python3 -m playwright install chromium   # once
make screenshots
```

It builds rubixd, starts it in demo mode with a throwaway data folder and the Vite dev
server on their own ports (9157 and 5183, or `SHOTS_API_PORT` / `SHOTS_WEB_PORT`),
clicks through the app, and writes PNGs to `docs/assets/screenshots/`, then stops both.
File names stay the same, so pages don't need editing; check the new images before
committing. The cost breakdown is only taken when Azure's public price list can be
reached. The script is `scripts/docs-screenshots/shoot.py`: add a shot there when a page
needs one.

## Demo videos

The demo videos are recorded the same way, from the real app in demo mode:

```sh
brew install ffmpeg                       # once, on top of the screenshot tools
make demo-videos                          # every scene
python3 scripts/demo-videos/record.py review-fix outro   # just these
```

Each scene becomes a 1080p, 60 fps MP4 in `build/videos/` (not committed). The script
draws a pointer with click ripples and the captions, so they're burned into the video.
Scenes that use the app run in real time and are captured with Chromium's screencast, so
record on a machine with a GPU for smooth motion; the outro (`?showcase=loader`, the
Rubix loader full screen) is stepped frame by frame and is always smooth. Ports are 9167
and 5193 (`VIDEO_API_PORT` / `VIDEO_WEB_PORT`). Add a scene to `SCENES` in
`scripts/demo-videos/record.py`.

## Training videos

Lessons are recorded like the demo videos, but paced by a voice: each line of the script has
its own action on screen, and the pointer moves with the words.

```sh
python3 scripts/training/voice.py 04                    # reads the lines in a free voice
python3 scripts/training/training.py record 04          # the video with its voice, and captions
```

The waits in a deploy play eight times as fast. To use your own voice instead:

```sh
python3 scripts/training/training.py script 04          # the lines to read out
python3 scripts/training/training.py split 04 take.m4a  # one recording, cut into a file a line
```

Read the script in one go with about three seconds between lines; any phone or laptop recording
works. `split` finds the pauses, evens out the volume and takes off background hum. `record`
then films the app to that timing. Without a voice you get a silent video, timed as if someone
were speaking. After a change in the app, run `record` again: the same voice fits.

Everything goes to `build/training/<lesson>/` (not committed): the voice, the MP4 and its
captions (`.vtt`). Lines about prices are left out when Azure's price list can't be reached.
Lessons are in `scripts/training/lessons`, their practice diagrams in `examples/training`.

### The live demo

Fifteen minutes in front of other architects: a web app goes from a template, through the company's rules and into its hub, to a deployment. The slides have the clips inside, so
they work without internet, and the words to say are in the speaker notes.

```sh
pip install pillow qrcode typst && npm install --no-save pptxgenjs   # once
python3 scripts/live-demo/clips.py       # films the nine steps from the real app
node scripts/live-demo/deck.js           # build/live-demo/rubix-live-demo.pptx
python3 papers/live-demo/build.py        # the run sheet
```

It starts from the Web tier template, and adds the rules in `examples/demo/company-rules.yaml` and `my-rule.yaml`. `clips.py` checks what the app says at each step, so run it before a demo to
know the steps still work.

**A narrated version** for people who can't be in the room is one film, paced by a voice:

```sh
python3 scripts/training/voice.py demo af_heart VOICE_DIR   # a free voice that runs on your computer
python3 scripts/live-demo/clips.py --narrated VOICE_DIR      # build/live-demo/rubix-live-demo-narrated.mp4
```

`VOICE_DIR` holds one sound file a paragraph of `scripts/live-demo/narration.txt`: `01.wav`, `02.wav` and so on. A
person's recording works the same way. The words aren't in the picture: they're a subtitle track in the file, which the
player turns on or off, and an `.srt` beside it. For the slides' clips, `--captions off` leaves the captions out.

The voice is [Kokoro](https://huggingface.co/hexgrad/Kokoro-82M), whose Apache 2.0 licence allows public and
commercial use. The top of `scripts/training/voice.py` says what to install. It reads from Kokoro's own pronunciation
dictionary, misaki, which needs Python 3.12 or older; a word it gets wrong goes in `SAY` in that file.

### The Learn pages

The written lessons are in `docs/learn`, one Markdown file each. A lesson's `lesson:` front matter gives its number,
track and links; `scripts/docs-site/learn.py` draws the map and the player from it when the site is built.

```sh
python3 scripts/training/walk.py          # does every written step in the app, and takes the pictures
RUBIX_TRAINING_DIR=build/training make docs   # the site with the films you've just made
```

**Publishing a film:** upload its `.mp4` and `.vtt` to the GitHub release tagged `training`, then run the *docs* workflow.
Make the release once, as a pre-release, so it's never offered as a version of Rubix:

```sh
gh release create training --prerelease --latest=false --title "Training films" --notes "Shown on the Learn pages."
gh release upload training build/training/0*/0?-*.{mp4,vtt} --clobber
gh workflow run docs.yml
```

A lesson without a film shows its picture and steps.
