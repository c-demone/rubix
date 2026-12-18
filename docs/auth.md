# Authentication and deploy safety

**Diagrams hold no secrets.** A diagram pins a `target` (tenant + scope) and names a
local *connection*. Each machine maps that name to its own identity.

**Connections are isolated.** Each has its own private directory (CLI config, temp key
files), keychain namespace and Terraform environment. Ambient credentials from the
user's shell (`ARM_*`, `AWS_*`, `GOOGLE_*`) are stripped before every run.

**Fail closed.** Before every plan, apply or destroy the backend checks that the live
identity matches the diagram's target. A mismatch stops the run before anything compiles.
Destroy additionally requires typing the target scope.

**Check without running.** `POST /connections/{id}/test` reports who a connection acts as
(`signed_in`), that it is fully configured (`ready`), that it needs a sign-in
(`sign_in_required`), or why it cannot be used (`error`). It is read-only. The user guide
for the Connections page is [connections.md](connections.md).

## Methods (strongest first)

| Cloud | Method | Stored secret |
|-------|--------|---------------|
| Azure | `interactive` (az CLI sign-in, private `AZURE_CONFIG_DIR`) | none |
| Azure | `oidc` (federated workload identity) | none |
| Azure | `managed-identity` | none |
| Azure | `sp-cert` | PFX in OS keychain |
| Azure | `sp-secret` | client secret in OS keychain (discouraged) |
| AWS | `sso` (IAM Identity Center) | none |
| AWS | `assume-role` | external id in keychain (optional) |
| AWS | `access-key` | secret key in keychain (discouraged) |
| GCP | `adc-user`, `impersonate`, `wif` | none |
| GCP | `sa-key` | JSON key in keychain (discouraged) |

Adding a cloud: implement `auth.Method` in `auth/<cloud>` and register it in `cmd/rubixd`.

## Known gaps

- `keystore` supports macOS (`security`) and Linux (`secret-tool`). Windows is not implemented.
- `sp-cert` keeps the PFX in the keychain; hardware-bound keys (TPM / Secure Enclave) are future work.
- Apply re-plans instead of applying the plan the user reviewed. Persisting an encrypted plan is future work.
- Azure `interactive` and the AWS/GCP CLIs require those CLIs to be installed.
- AWS/GCP compilers are not implemented; their auth methods are.
- State is local per diagram and connection, encrypted with a key in the OS keychain (see [Where state lives](state.md)). Shared state in Azure Storage is future work.
