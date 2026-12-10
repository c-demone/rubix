# Connections

A connection is how Rubix signs in to a cloud subscription. Plan, Deploy and Destroy
run against the connection picked in the top bar. Diagrams never hold credentials:
they name a tenant and subscription, and every run checks that the connection's
signed-in identity matches them before anything starts.

## Add a connection

1. Open **Connections** in the left rail (or the link icon next to the picker in the top bar).
2. Click **Add connection**.
3. Choose how to sign in. Methods are listed safest first:

   | Method | What is stored | When to use it |
   |---|---|---|
   | **Sign in with Azure** (recommended) | nothing secret | Your own account. MFA, Conditional Access and PIM apply. |
   | Managed identity | nothing | Rubix running on an Azure VM or runner with an identity attached. |
   | Federated identity (OIDC) | nothing | CI or a workload identity trusted by your identity provider. |
   | Service principal (certificate) | PFX in the OS keychain | Enterprise service principals. |
   | Service principal (client secret) | secret in the OS keychain | Discouraged: a leaked secret works until it expires. |

4. Give it a name and enter the **tenant ID** and **subscription ID**. `az account show`
   prints both, or find them in the Azure portal under *Subscriptions*.
5. Fill in the method's fields and click **Add**. Browser sign-in opens your browser
   straight away; other methods are tested right after they are saved.

Secret fields (client secret, certificate, certificate password) are sent once to the
local Rubix backend, which stores them in the OS keychain. They are never written to
disk or kept by the app.

## Status

| Status | Meaning |
|---|---|
| Signed in | Azure confirmed the identity just now. |
| Ready | Everything the method needs is stored. Azure confirms the identity when a run starts. |
| Sign-in needed | Never signed in, or the session expired. Click **Sign in**. |
| Error | Anything else, such as a tenant or subscription that doesn't match, or a missing Azure CLI. |

**Test** is read-only: it never deploys anything and never runs Terraform.

## SSH key

Each connection has its own SSH public key, used for Linux VMs whose diagram has no key
of its own. Open **SSH key** on a connection card to set it, or click **Use ~/.ssh key**.
Only public keys (`.pub`) are ever read.

## Lookups

Rubix also uses the connection, read-only, to fill the inspector's VM size, disk type and
region choices from your subscription, and to check sizes and vCPU quota before Plan and
Deploy (see [Choices from Azure](editing.md#choices-from-azure)), and to search your
directory for Entra users, groups and apps. Every Azure sign-in method can do this:

| Method | How Rubix gets a short-lived lookup token |
|---|---|
| Browser sign-in | From the connection's Azure CLI session |
| Federated identity (OIDC) | Trades the token in the token file (read fresh each time) |
| Managed identity | From the machine Rubix runs on: the VM's metadata service, or the endpoint App Service and Container Apps provide |
| Service principal (certificate) | Signs a short-lived request with the certificate's key; the key isn't sent anywhere |
| Service principal (secret) | Sends the secret to Microsoft Entra ID |

Tokens are held in memory only. A managed identity connection only works with Rubix
running on Azure; elsewhere, lookups fall back to Azure's public price list and the
search says so. The answers are cached for a day in the Rubix cache folder; they say
what the subscription can use, never anything secret.

## What the account needs

The account a connection signs in with (you, a service principal or a managed identity)
is the one Terraform deploys as. On the subscription, or on the resource groups Rubix
creates, it needs:

- **Contributor**, to create the resources; and
- **User Access Administrator** (or **Owner**, which includes both), because Rubix
  creates role assignments: managed identities' roles, *reads from* and *writes to* grants, roles for
  Entra users and groups, and **Key Vault Secrets Officer** for itself on a vault that
  keeps generated admin passwords.
- **A custom role defined for the whole subscription** also needs permission to create
  roles there (Owner or User Access Administrator on the subscription).

**Plan** works with less: Reader is enough to see what would change.

To **search the directory** when granting roles to Entra users, groups and apps, the
account also needs to read Microsoft Entra ID:

- **Browser sign-in**: most members of a directory can already read its users, groups
  and apps. Guest accounts, or directories that restrict this, can't; type object IDs
  instead.
- **Service principal, managed identity or federated identity**: Microsoft Graph application permissions **User.Read.All**,
  **Group.Read.All** and **Application.Read.All** (or **Directory.Read.All** for all
  three), with admin consent. Without them, deploying works as before; only the search
  is unavailable.

Search results are fetched when you type and never stored on disk.

**Lustre Blob integration** needs the same read access at Deploy: Terraform looks up
Azure's HPC Cache Resource Provider in your directory (by its app ID) to grant it roles
on the storage account. Without it, Plan stops with a Microsoft Graph permission error.

Signing in to VMs with Entra ID is separate: it's for the people who log in to the
machines, and is granted per VM (Virtual Machine User Login or Administrator Login). See
[Signing in with Entra ID](editing.md#signing-in-with-entra-id).

## Where things are kept

- `connection.json` (no secrets), mode `0600`, in a per-connection folder (`0700`) under
  the Rubix data directory.
- Azure CLI sign-in state in that folder (`AZURE_CONFIG_DIR`), so tenants never mix.
- Secrets in the OS keychain: macOS Keychain, Windows Credential Manager (entries named
  `app.rubix:…`), or Linux Secret Service.

Deleting a connection removes its folder and its keychain entries.

## Requirements

**Sign in with Azure** needs the [Azure CLI](https://aka.ms/installazurecli).
