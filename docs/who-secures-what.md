# Who secures what

Rubix runs on your computer and signs in to Azure as you. It has no servers and no accounts of its
own, so security is shared between three parties:

| | Secures |
|---|---|
| **Your organisation** | Who can sign in, from which computers and networks, and what they may change in Azure |
| **Rubix** | What it keeps on your computer, what it sends out, and checking before it changes anything |
| **You** | Your computer, the diagrams you share, and how you choose to connect |

Rubix can't give anyone access they don't already have. Whatever a person could do with the Azure
portal or CLI is the most they can do with Rubix, and every rule your organisation sets in Azure
still applies.

## Your organisation

### Only from company computers or the company network

This is set in Microsoft Entra ID, not in Rubix, so it covers the portal, the Azure CLI and Rubix
together. When you connect by signing in, Rubix uses the Azure CLI's sign-in. A Conditional Access
policy on the **Windows Azure Service Management API** resource applies to it, and can require:

- a compliant or company-managed device
- a named network location, such as your VPN or office
- multifactor authentication

Someone at a home computer who doesn't meet the policy is refused by Microsoft before Rubix gets
a token. Microsoft's guide:
[Conditional Access target resources](https://learn.microsoft.com/entra/identity/conditional-access/concept-conditional-access-cloud-apps).

!!! warning "Service principals are different"
    A policy for users doesn't cover a service principal. Its secret or certificate works from any
    computer that has a copy, unless you also use
    [Conditional Access for workload identities](https://learn.microsoft.com/entra/identity/conditional-access/workload-identity),
    which has its own licence. It doesn't cover managed identities; those only work from the Azure
    resource they belong to. For people at desks, prefer signing in.

### What they may change

| Control | What it does with Rubix |
|---|---|
| **Azure roles** | Plan and Deploy fail if the signed-in person lacks the role. Give people the smallest scope they need, such as one subscription. |
| **Azure Policy** | Azure refuses a deployment that breaks a deny policy. You can write the same rule [as a Rubix rule](guardrails.md), so it shows on the canvas first. |
| **Privileged Identity Management** | Rubix works with a role that's activated for a few hours. When it ends, so does the ability to deploy. |
| **Hub ownership** | Rubix never edits a hub that someone else owns. It writes [a request](hub.md) for its owner. |
| **Activity log** | Azure records each change with the identity that made it. Rubix's own log on the computer is a convenience, not an audit trail. |

## Rubix

- **Keys and secrets** go in the operating system's keychain. The Azure CLI's sign-in stays in a
  private folder for each connection that other users of the computer can't open.
  [Where things are kept](connections.md#where-things-are-kept).
- **State**, which can hold secrets, is [encrypted](state.md) before it's stored, on your computer or
  in Azure Storage. The key stays in the keychain or in your Key Vault.
- **The wrong subscription** is caught: before every run Rubix checks that the signed-in identity
  matches the tenant and subscription the diagram is for, and stops if not.
- **Production** diagrams [can't be destroyed](production.md), and deleting anything needs a change window.
- **Its background service** listens only on your own computer (127.0.0.1) and answers only to the
  token made each time Rubix opens.
- **OpenTofu providers** are pinned in a lock file with their checksums, so a changed download is refused.
- **Diagnostics** are masked, and nothing is sent: you copy them yourself.

### What Rubix connects to

There's no telemetry. For a firewall or proxy allow-list:

| Address | Why | When |
|---|---|---|
| `login.microsoftonline.com`, `management.azure.com`, `graph.microsoft.com` | Sign-in, deploying and reading Azure | With an Azure connection |
| Your storage accounts and key vaults | State, vault secrets | If you use them |
| `prices.azure.com` | Azure's public price list | Cost estimates |
| `registry.opentofu.org`, `github.com` and GitHub's download addresses | OpenTofu's providers | The first Plan or Deploy |
| `github.com` | New versions of Rubix | Checking for updates |
| `arch-center.azureedge.net` | Microsoft's icon set | If you download the icons |
| The AI provider you pick | The Assistant | Off until you set it up |

### What the Assistant sends

The Assistant is off until you choose a provider. It then sends your messages and the open diagram's
design: names, sizes, address ranges and rules. Rubix replaces these with stand-ins before
anything leaves, and puts the real values back in the answer and in any change it proposes:

- subscription, tenant and object IDs, including those inside resource IDs
- email addresses
- passwords, SSH keys and VM scripts in the diagram

!!! warning "Version 0.8.0 sent the real values"
    Later versions use the stand-ins. If you used the Assistant in v0.8.0 with an outside provider, change
    any passwords or keys that were typed into those diagrams.

Names and address ranges do go. If your organisation doesn't allow that, use a model running on your
own computer or network, or leave the Assistant off. An
[AI agent you connect yourself](agents.md), such as Claude Code, reads the diagram as it is, without
stand-ins.

## You

- **Treat a diagram like an architecture document.** A `.rbx` file is plain text. It holds no
  sign-in, but it shows your networks, names and subscription IDs. Keep it where you'd keep any
  internal design.
- **Don't put secrets in a diagram.** Anything typed into a VM's password or script fields is saved in
  the file. Keep secrets in a key vault and give the VM a managed identity to read them.
- **Prefer signing in** to a service principal secret. If you must use one, give it a small scope and
  a short life.
- **Lock and encrypt your computer.** While you're signed in, someone at your keyboard can do what you can.
- **Read the plan** before you deploy.

## Limits to know about

- Rubix's installers aren't signed yet, so Windows and macOS warn when you open them.
  Download only from the [download page](download.md).
- Rubix can't enforce who uses it. Anyone can install it; what they can reach is decided by your
  organisation's sign-in and roles.
- The checks in Rubix help you get a design right. The limits that hold for everyone are the ones set in Azure.

Found a security problem in Rubix? Please [report it privately](https://github.com/c-demone/rubix/security/advisories/new).
