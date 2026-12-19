# Where state lives

Every deployment has a **state**: the engine's (OpenTofu's or Terraform's) record of
what it created, used to work out the next change. State is a full copy of every
resource's settings, **secrets included**: generated VM passwords, storage account keys,
Log Analytics keys. Marking a value `sensitive` only hides it from the log; it is still
in the state.

So Rubix never stores state in plain text.

## How it's protected

![Where state lives and how it's protected](assets/diagrams/state-light.svg#only-light)
![Where state lives and how it's protected](assets/diagrams/state-dark.svg#only-dark)

- **Encrypted at rest.** Rubix itself is the engine's state backend. Each time the engine
  saves state, Rubix encrypts it with **AES-256-GCM** under a new random data key, and
  wraps that data key with a key kept in your **OS keychain** (macOS Keychain, Windows
  Credential Manager, Linux Secret Service). Rubix creates that key the first time it
  needs it.
- **Plain text only in memory.** The engine reads and writes state over a connection to
  rubixd on `127.0.0.1`, on a new port for each run, with a token only that run's engine
  gets. Plan files stay in the run's own folder (readable only by you) and are deleted
  after the run.
- **Locked during a run.** A second run on the same diagram and connection waits its turn
  instead of writing over the first one's state.
- **Backups stay encrypted.** The copies kept before each Destroy and deleting Deploy
  (`state-backups/`, see [Production and live systems](production.md#state-backups-and-the-deploy-log))
  are the encrypted files, never decrypted.

Each diagram has one state per connection it deploys with, in `state/` in Rubix's data
folder: `<diagram id>-<connection id>.rbxstate`.

### Upgrading from an earlier version

State kept by Rubix 0.7 and earlier was plain text in the run folder. The first run of
each diagram after the upgrade encrypts it into the store and deletes the plain copy (the
dock says so). Plain backups in `state-backups/` are encrypted when Rubix starts.

## Keeping secrets out of state

Encryption protects state; the safest secret is one that never gets there.

**Storage account keys.** The azurerm provider reads every storage account's access keys
when it refreshes, and keeps them in state, **even with shared key access off**. It skips
them only when the identity deploying isn't allowed to list keys. So deploy with the
**Rubix deployer role** rather than Owner or Contributor:

1. Open the **Rubix deployer role** template and deploy it once per subscription, signed in
   as an Owner (or User Access Administrator). It creates the custom role *Rubix Deployer*,
   assignable anywhere in the subscription.
2. Assign *Rubix Deployer* on the subscription to the identity your connection signs in
   with (a service principal, managed identity, or yourself), and remove its Owner or
   Contributor assignment.

The role allows everything Contributor does, plus what Rubix needs that Contributor
lacks: role assignments (managed identity grants, Key Vault access), custom roles, and the
delete locks on production resource groups. It leaves out listing or regenerating storage
keys, account and service SAS, policy changes, and elevating access.

Because it can grant roles, treat it like Owner: assign it to deployment identities only,
and when you assign it, use Azure's **conditions** to limit which roles it may grant (for
example, everything except Owner, User Access Administrator and Role Based Access Control
Administrator).

Trade-off: anything that needs a storage key from the deployment can't get one. SMB file
shares still keep shared key access on, but their keys aren't read into state; mount them
with keys fetched another way (or use NFS or Entra ID).

**Windows admin passwords.** The password Rubix generates is kept in the diagram's key
vault, and it's also in state: the VM's `admin_password` has no write-only form in the
azurerm provider yet, so it is stored with the VM. State encryption protects it. When the
provider adds one, Rubix will switch to it.

**Log Analytics workspace keys** are read on every refresh and stay in state (encrypted).

## Shared state in Azure Storage

So a team can deploy one diagram, and so losing a laptop doesn't lose state, keep it in
Azure: **Settings › State › This diagram › Shared, in Azure Storage**, with a storage
account, a container and a Key Vault key. It's saved in the diagram's `.rbx` (names only),
so everyone who opens the diagram uses the same state.

- Each diagram is one blob, `<diagram id>.rbxstate`, encrypted the same way, but its data
  key is wrapped by the **Key Vault key** (RSA-OAEP-256): the key never leaves the vault,
  and every unwrap is in the vault's logs.
- Reading state needs **two separate roles**: *Storage Blob Data Contributor* on the
  container, and *Key Vault Crypto User* on the key. Someone with only blob access sees
  ciphertext.
- Rubix signs in to Storage and Key Vault with the deploying connection (Entra ID tokens;
  storage account keys are never used).
- A run holds a 60-second lease on `<diagram id>.lock`, renewed while it runs. Someone else
  deploying at the same time is told who holds it; a crashed run's lock lapses by itself.
- State already on this computer **moves** to Azure on the next run: written, read back
  and compared, then the local copy is removed. If both places have state, Rubix stops and
  leaves the choice to you.

### Setting up the storage

Two templates create it:

- **State storage (personal)**: for one person or a small team. A storage account (shared
  keys off, versioning, 30-day soft delete, zone-redundant) with a `tfstate` container,
  and a key vault (RBAC only, purge protection) with a `state` key. Rename the account and
  vault (their names are global), Deploy, then grant whoever deploys from it *Storage Blob
  Data Contributor* on the container and *Key Vault Crypto User* on the key. Set the
  diagrams that use it to account, `tfstate` and
  `https://<vault>.vault.azure.net/keys/state`.
- **State storage (enterprise)**: production and non-production accounts and vaults, a
  container and a key per team, and logs of every read and unwrap. See the
  [platform-team guide](platform-state.md).

A storage account's **Containers** and **Soft delete**, and a key vault's **Keys**, are
also in the inspector (Advanced) for any diagram.

### Checked before every run

Review (with a connection chosen) and every Plan, Deploy and Destroy look at where shared
state lives, with the deploying connection's Reader access:

| Check | If it fails |
|---|---|
| The storage account takes **Entra ID only** (shared key access off) | Stops a production Deploy |
| **No anonymous** blob access | Stops a production Deploy |
| **Blob versioning** and **soft delete** are on | Stops a production Deploy |
| The key vault has **purge protection** | Stops a production Deploy |
| The vault uses **Azure RBAC** (not access policies) | Warning |
| The account is reachable from **any network** | Warning |
| Rubix can't see the account or vault at all | Warning: give the connection Reader on them |

Outside production these are warnings in Review and the dock's log. Both State storage
templates pass them.

**Which role you deploy with.** When a diagram has storage accounts, the same check says
if the connection deploys as **Owner** or **Contributor**: then the azurerm provider reads
the accounts' keys into state (encrypted, but there). Deploying as *Rubix Deployer* keeps
them out. This one is only ever a warning.

**Production.** A production diagram on local state gets a Review warning,
`state.production-local`. Turn on **Settings › State › Production diagrams must use shared
state** to refuse its Deploy until it has an Azure location.

## Restoring an earlier state, and stuck locks

**Settings › State › State now** shows, for the open diagram and its connection, where the
state is, the versions kept, and who holds the lock, if anyone.

- **Versions.** On this computer Rubix keeps the 20 states before the current one; in
  Azure every blob version is kept (blob versioning). **Restore…** makes one of them the
  current state, after you type the diagram's name. It's written as a new state with the
  next serial, so the engine treats it as the newest, and the state it replaces stays in
  the list: a restore can be undone the same way. A version from another deployment
  (different lineage) is refused. Run **Plan** afterwards to see what differs from Azure.
- **Force unlock…** breaks a lock left by a run that couldn't release it, for example a
  laptop that went to sleep mid-Deploy (shared locks also lapse by themselves within a
  minute). Only use it when no run is going anywhere: a run still going would carry on
  unlocked. Rubix refuses while a run of the diagram is going on this computer.

Both are recorded in the deploy log (`deploy-log.jsonl`) with who and when.

## Limits today

- State on this computer is readable only with **this computer's** keychain key, for
  **your** user. If the keychain entry is lost (a new laptop, a reset keychain), so is the
  state: use shared state for anything that matters.
- Shared state works with the Azure connection types that can get tokens (all but the
  AWS and GCP ones).
- Demo mode keeps no state.

## Break-glass: reading state without the app

`rubixd` can read the store from the command line, as the same user on the same computer
(it needs the same keychain key):

```sh
rubixd state list                          # what's kept: key, serial, when, by whom
rubixd state pull <key> > state.rbxstate   # as stored (encrypted)
rubixd state pull <key> --decrypt > terraform.tfstate   # plain JSON: holds secrets
```

On macOS `rubixd` is inside the app: `/Applications/Rubix.app/Contents/Resources/rubixd`.
Delete a decrypted copy as soon as you're done with it.

### The stored format

Each `.rbxstate` file is JSON, so state can be recovered with standard tools if Rubix is
gone:

```json
{
  "format": "rubix-state/1",
  "kek": "keychain:local",
  "wrapped_dek": "<base64: nonce || AES-256-GCM(data key), AAD = the kek string>",
  "nonce": "<base64, 12 bytes>",
  "ciphertext": "<base64: AES-256-GCM of the state JSON>",
  "serial": 42,
  "lineage": "<the state's lineage>",
  "written_by": "<who was signed in>",
  "written_at": "2026-12-18T20:01:02Z"
}
```

The ciphertext's additional authenticated data is `format`, `kek`, `serial` and `lineage`
joined by newlines, so changing any of them makes decryption fail. The keychain key is
the base64 of 32 bytes, stored under service `app.rubix`, account `rubix-state/kek-local`
(on Windows, the credential `app.rubix:rubix-state/kek-local`; on macOS the stored value
is that base64 text, hex-encoded).
