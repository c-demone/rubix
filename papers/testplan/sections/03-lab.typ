// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

#section("server", [The lab])

#lead[Everything here runs on your MacBook and one personal Azure subscription. Windows and
Linux are needed only for R9, and both can be free virtual machines on the Mac.]

== Machines

#table(
  columns: (1fr, 2fr, auto),
  [Machine], [Used for], [Cost],
  [Your MacBook (Apple silicon)], [Everything: builds, demo mode, the Azure CLI, the live sessions, the second machine in R13 if you have no other], [free],
  [A Windows machine], [R9: the `.exe` installer, `tofu.exe`, Credential Manager, the in-app update. Any Windows PC you have, or Windows 11 on Arm in UTM on the Mac (it runs the x64 build through emulation)], [free],
  [A Linux machine], [R9: the AppImage and `.deb`, Secret Service. R13: the second machine for the state lock. Ubuntu in UTM, or your Linux server], [free],
)

== Accounts and identities

#table(
  columns: (1fr, 2fr),
  [What], [Why],
  [A personal Azure subscription, used for nothing else], [So a budget alert and `az group list` see only test resources. Its identity needs Contributor plus User Access Administrator (or Owner): the examples create role assignments, and production locks need `Microsoft.Authorization/locks/*`.],
  [A second subscription, if you have one], [R10 and R11 file 08: one connection, two subscriptions.],
  [A browser sign-in connection in Rubix], [The main connection for every session. Your SSH public key goes on it (Connections page).],
  [A test service principal], [R13: the Rubix Deployer role and the other sign-in methods. Created for the session, deleted after it.],
  [Model provider keys], [R8: Anthropic, OpenAI, Google, a GitHub token with Models read, and Ollama locally. Set a spending limit in each provider's console before you start.],
)

== Tools

```sh
brew install opentofu azure-cli          # OpenTofu 1.11 or later; az for sign-in and checks
brew install --cask drawio               # R2: open the draw.io export
pip install playwright pillow            # make smoke and make screenshots
python3 -m playwright install chromium
pip install -r docs/requirements.txt     # make docs-build
```

Terraform 1.11 or later is needed only for the engine-switch checks in R7. Claude Code (or
Claude Desktop) is needed for the agent checks in R8, and Microsoft Word to open the design
doc in R8.

== Where things are

#table(
  columns: (1fr, 2fr),
  [Path], [What],
  [`examples/real-test/`], [The nine live diagrams, with their README of costs and checks. Made by `scripts/real-test/make_examples.py`.],
  [`examples/packs/contoso-standards.yaml`], [The example rule pack, for R5.],
  [`examples/agent/rubix`], [The skill file for Claude Code, for R8.],
  [Rubix's data folder], [`deploy-log.jsonl`, `state/`, `state-backups/`, `deployed/`, `history/runs.jsonl`. It's `~/Library/Application Support/Rubix` on macOS, `%APPDATA%\Rubix` on Windows and `~/.config/Rubix` on Linux.],
)

#callout(kind: "warn", title: [Keep secrets off the sheets])[
  Record sheets and the issue log hold what happened, never a key, a password, a service
  principal secret or a full subscription ID. Copy Diagnostics already redacts; paste that
  instead of screenshots of Settings.
]
