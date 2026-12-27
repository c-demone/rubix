// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R3", [Identity and access],
  materials: [Demo mode with the demo directory; a new diagram with a resource group, a VNet and subnet, a Linux VM, a Windows VM, a scale set, a storage account with an SMB share, a key vault and an Azure Managed Lustre box. About an hour.],
  lab([Turn on the Linux VM's own identity; make a user-assigned identity from the same section and open it from the resource group's inspector.],
    see: [An identity badge on the VM; the identity lists what uses it and its roles.]),
  lab([Draw *reads from* VM → storage, then *writes to*. Turn **Grants** on in the top bar, then open the Access view.],
    see: [Storage Blob Data Reader, replaced by Contributor on *writes to*; SMB Share Reader for the share; in the Access view only grants are drawn and other boxes fade.],
    record: [The role names shown, and the matching `azurerm_role_assignment` lines in Plan.]),
  lab([Add a built-in role from the picker, a custom role, a directory user and a principal by pasted object ID.],
    see: [All four in the Access and Roles lists.]),
  lab([Give a workload Owner. Add the Windows VM with no vault for its password; then pick the vault.],
    see: [Review flags Owner; `secrets.password-in-diagram`, then `kv.password-vault-closed` until the vault is set; Plan stores a generated password as a Key Vault secret.]),
  lab([Turn on *Sign in with Entra ID* on the Linux VM and the scale set; add who can sign in; turn the identity off; grant a login role on a VM without sign-in; put the VM behind a firewall without Entra's endpoints.],
    see: [`vm.entra-login-no-identity`, `vm.login-role-without-entra` with a Fix, and `vm.entra-login-firewall` with a Fix that adds the rule; the same checks on the scale set.]),
  lab([Connect Lustre to the storage account (*imports from and exports to*) and Plan.],
    see: [The containers, `hsm_setting` and the HPC Cache Resource Provider roles in the Plan.]),
)
