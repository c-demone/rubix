# Platform-team guide: shared state for many teams

This page is for the team that runs Azure for others. It sets up state storage that
workload teams use but can't read each other's secrets from, and that the platform team
manages without being able to decrypt. How state is protected is on
[Where state lives](state.md).

## The layout

```
Management subscription (platform team)
├─ rg-terraform-state-prod           rg-terraform-state-nonprod
│  ├─ sttfstateprod                  ├─ sttfstatenonprod
│  │   ├─ container team-hpc         │   ├─ container team-hpc
│  │   └─ container team-web         │   └─ container team-web
│  └─ kv-tfstate-prod                └─ kv-tfstate-nonprod
│      ├─ key team-hpc                   ├─ key team-hpc
│      └─ key team-web                   └─ key team-web
└─ log-tfstate (who read or wrote state, who unwrapped which key)
```

- **Production and non-production are separate** accounts and vaults, so a non-production
  role can never reach production state.
- **One container and one key per team.** A team reads only its own state.
- **The platform team manages storage but can't decrypt it:** it holds no crypto role on
  team keys.
- Accounts: shared keys off (Entra ID only), versioning, 30-day soft delete for blobs and
  containers, zone-redundant. Vaults: RBAC only, purge protection. Both send their logs to
  the workspace.
- The diagram is **production**, so every resource group gets a delete lock, and Rubix
  refuses to destroy the storage or the keys.

## Set it up

1. In Rubix, open the **State storage (enterprise)** template.
2. Rename the storage accounts and key vaults: their names are global across Azure.
3. List your teams: each account's **Containers** and each vault's **Keys** (inspector ›
   Advanced), one per line, the same names in both.
4. Point the diagram at the management subscription and **Deploy**, signed in as someone
   with Owner on it. Rubix gives that identity *Key Vault Crypto Officer* on each vault so
   it can create the keys.
5. Grant each team, for **its own** container and key only:

    | Role | Scope |
    |---|---|
    | Storage Blob Data Contributor | the team's container (`.../blobServices/default/containers/team-hpc`) |
    | Key Vault Crypto User | the team's key (`.../vaults/kv-tfstate-prod/keys/team-hpc`) |

    Grant them to the team's deployment identities (a group or its service principals),
    in prod and non-prod separately, with your usual RBAC tooling (the portal, `az role
    assignment create`, or your landing-zone code).

6. Give each team its three values for **Settings › State › This diagram**: the storage
   account, its container, and its key's ID
   (`https://kv-tfstate-prod.vault.azure.net/keys/team-hpc`).

The bootstrap diagram's own state stays on the computer that deployed it (it can't live
in the storage it creates). Keep that computer's keychain backed up, or move this
diagram's state into a container of its own once the storage exists.

## Narrow the network

The template leaves the accounts and vaults reachable from any network, protected by
Entra ID roles, because Rubix on each deploying computer has to reach them. Once you know
where deploys run (a jump host, a build agent subnet, your VPN's addresses), narrow it:

- Vaults: inspector › *Network access* › selected networks or private only.
- Accounts: *Private only*, with a private endpoint in the subnet deploys run from.

## Onboard a team

1. Add the team's name to both accounts' **Containers** and both vaults' **Keys**, and
   **Deploy** the state diagram (adding is never destructive).
2. Grant the two roles above.
3. Send the team its account, container and key ID.

## Rotate a key

Create a new version of the team's key in Key Vault. New state writes use it; old
versions still unwrap existing state, so don't disable them until every state blob has
been written again (any Deploy or Plan that changes state does that).

## Recover

- **A bad write or rollback:** blob versioning keeps every earlier state. Restore a
  version in the portal (or with `az storage blob`), then run **Plan** in Rubix.
- **A deleted blob or container:** soft delete keeps it for 30 days.
- **A stuck lock:** each run holds a 60-second lease on `<diagram id>.lock`, renewed while
  it runs, so a crashed run's lock frees itself within a minute. If it doesn't, break the
  lease on that blob in the portal.
- **Rubix unavailable:** the format is documented on [Where state lives](state.md#the-stored-format).
  Unwrap the data key with the team's key, then decrypt with AES-256-GCM.
