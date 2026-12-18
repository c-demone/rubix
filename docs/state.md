# Where state lives

Every deployment has a **state**: the engine's (OpenTofu's or Terraform's) record of
what it created, used to work out the next change. State is a full copy of every
resource's settings, **secrets included**: generated VM passwords, storage account keys,
Log Analytics keys. Marking a value `sensitive` only hides it from the log; it is still
in the state.

So Rubix never stores state in plain text.

## How it's protected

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

## Limits today

- The key is in **this computer's** keychain, for **your** user. Another computer or
  another user can't read the state, and if the keychain entry is lost (a new laptop, a
  reset keychain), so is the state. Keep a backup of your keychain, or wait for shared
  state.
- **Shared state in Azure Storage**, with the key in an **Azure Key Vault** so a team can
  work on one deployment, is coming in a later release. Then losing a laptop no longer
  loses state.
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
