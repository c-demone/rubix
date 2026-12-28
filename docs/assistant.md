# Assistant

The assistant designs, explains and changes diagrams with you, in a chat beside the canvas. It works
through Rubix's own tools, the same ones [your AI agent](agents.md) uses: it reads the open diagram and
checks designs with validation, Review and the network model. When it changes something, the change
appears on the canvas as a **proposal** for you to accept or reject.

## Set it up

Open **Settings › Assistant** (or the sparkle in the left rail, then **Set up the assistant**) and pick
a model:

| Choice | What you need |
|---|---|
| **Anthropic Claude** | An API key from console.anthropic.com |
| **OpenAI GPT** | An API key from platform.openai.com |
| **Google Gemini** | An API key from Google AI Studio |
| **GitHub Copilot** (GitHub Models) | A fine-grained GitHub token with the **Models (read)** permission |
| **Local model** | Ollama (or any OpenAI-compatible server) running on your machine. Nothing leaves it. |

Paste the key and click **Save key**. Rubix keeps it in your OS keychain and never shows it again.
**Model** starts from a sensible default (shown greyed); type any model your account has.

## Use it

Open the chat from the sparkle in the left rail, and ask:

- *"Build a small web app for my shop: two web servers behind a load balancer, secrets in Key Vault, nothing else public."*
- *"Review the open diagram and explain the errors."*
- *"Can the compute nodes reach the login node on port 22? Why?"*
- *"What would a D8s v5 cost instead, and is it available in my subscription?"*

Each step it takes shows as a line (✓ *Ran Review*, ✓ *Checked connectivity*, ✓ *Priced it*).
The proposal card on the canvas lists what it adds, removes and changes, and what Review finds.
**Accept** applies it as one edit (Undo takes it back), and **Reject…** can say why. **Stop** ends a
long answer, and **New chat** starts over. Closing the
Assistant's tab keeps the chat and anything half typed.

The footer counts the tokens the chat has used, which is what your provider bills you for.

### Earlier chats

Each diagram has its own chats. Open a diagram and its last chat is back, also after you quit Rubix;
the clock at the top of the chat lists the earlier ones, to reopen or delete. Carrying on an old chat
sends its messages to the provider you have picked now.

![The clock's list of earlier chats about the open diagram](assets/screenshots/assistant-history.png)

Chats are saved on this computer only, in Rubix's [data folder](files.md#where-things-are-kept-desktop).
API keys are never part of them. **Settings › Assistant › Keep chats for** sets how many days a chat is
kept after its last message (30 unless you change it; 0 saves none), and **Delete all chats…** removes
every diagram's. A copy made with Save As shares its original's chats; a dev copy or a diagram made
from a template starts with none.

### Build from a statement

Describe what you need and the assistant drafts the whole design. Before you see anything, Rubix
checks the draft: it **validates** it, runs **Review**, and **checks connectivity** for the flows the
assistant says must work (users to the load balancer on 443) and must not (SSH from the internet).
Errors, new warnings and wrong flows go back to the assistant to fix (*↺ Rubix checked the draft and
sent it back: 4 problems to fix*), until the draft is clean. Then it's proposed, with the flows and
Review counts it passed. A warning stays only when the design needs it, with a reason you'll read on
the card. If the model can't fix something after four drafts, you see the last one marked with what's
still wrong.

![The assistant's first draft sent back by Rubix's checks, then the clean proposal](assets/screenshots/assistant-build.png)

![The accepted design on the canvas](assets/screenshots/assistant-accepted.png)

The assistant follows a design playbook: subnets by role with an NSG each, no public IPs on VMs,
Bastion for admin access, internet traffic only to a load balancer, NAT gateway for outbound, private
endpoints for storage and Key Vault, managed identities instead of keys, two zones for what users
depend on, Log Analytics, and a reference-architecture layout. It prices the result from the live
price list and looks up sizes your subscription can use, instead of guessing.

### Explain a finding

Every finding in **Review** has **Explain**: it opens the chat with the finding, and the assistant
says what it means for this design, why the rule exists and the smallest fix, and offers to propose it.

![Explain on a Review finding](assets/screenshots/review-explain.png)

### Write the design doc

**File › Write Design Doc…** (or **Design doc** at the top of the chat, or just ask for it) writes a
design document for the diagram that's open, however it got there: drawn by hand, opened from a
file, or built by the assistant. It has:

- **Overview**, with the diagram's picture (drawn as File › Export draws it)
- **Architecture**, with every resource, where it sits and its main settings
- **Network flows**: networks and subnets with their address ranges, NSGs and outbound path; what the
  internet reaches and through which rule (from Rubix's network model); traffic between resources; every NSG rule
- **Security posture**: exposure, public IPs, NSG coverage, Bastion, private endpoints, identities,
  Key Vault and storage settings, and Review's findings
- **Cost**: the estimate from Azure's price list, line by line, against the budget
- **Deploy and operate**: how it's deployed, where state is kept, production protections, budget,
  logs, required tags, and the inputs to fill in

**Rubix computes every fact and number; the model only writes the prose around them.** Before the
document is shown, Rubix removes any sentence with a number that didn't come from its own facts. Preview
it in the window, then download it as **Word** (.docx), **PDF**, or **Markdown** (a .zip with the
`.md` and the picture beside it, so it works in Git hosts and wikis). In demo mode a demo writer
writes plain prose from the facts.

![The design doc for the small-business web app, written in demo mode](assets/screenshots/design-doc.png)

### What it sends

Your messages and the open diagram's design (names, sizes, address ranges, rules)
go to the provider you picked. Your cloud sign-in, API keys and Terraform state never do.
Subscription, tenant and object IDs, email addresses, and any passwords, SSH keys or VM scripts in the
diagram are swapped for stand-ins first, and swapped back in what it answers and proposes.
[Who secures what](who-secures-what.md#what-the-assistant-sends) has the whole list. Prices and pick lists are looked up by Rubix, not the model. The assistant can't plan, deploy or
destroy: you do that in Rubix, as always.

In **demo mode** a demo assistant answers without any setup. It runs Review, explains findings from
the rule's own text, and builds a few designs (a web app, a Slurm cluster, CycleCloud, a landing zone)
through the same checks, so you can see the loop.
