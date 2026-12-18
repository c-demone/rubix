# Getting help

## Report a problem

**Help › Report a Problem…** opens a new GitHub issue. Paste the diagnostics into it.

## Copy diagnostics

**Help › Copy Diagnostics** (or **Settings › Help › Copy diagnostics**) puts a report on the
clipboard, ready to paste into an issue as a JSON block. It holds:

| Part | What's in it |
|---|---|
| Versions | Rubix, operating system, Go, the engine (OpenTofu or Terraform and its version, or *demo*), azurerm major |
| Connections | Name, cloud, sign-in method, tenant and subscription (masked), whether it's production |
| Runs | The newest 10 Plan, Deploy and Destroy runs: what, when, outcome, error |
| Last failure | The warnings and errors of the newest failed run (up to 50 lines) |
| Diagram | The open diagram, without secrets |
| Client | Desktop or browser, window size |

Before anything leaves rubixd it's cleaned:

- **Removed:** admin passwords, SSH keys, user data and custom data (scripts can hold secrets),
  connection parameters, and any `password=`, `secret=`, `token=`, `key=`, `AccountKey=` or
  `sig=` value. Bearer tokens become `Bearer (removed)`.
- **Masked:** every GUID (tenant, subscription, object IDs) keeps only its last 4 characters,
  `xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx7777`, enough to tell two apart; emails keep only the
  domain, `***@example.com`.

Nothing is sent anywhere: the report only goes where you paste it. Read it before you post it.
