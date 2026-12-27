// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R5", [Review, rules, tags and costs],
  materials: [Demo mode; `examples/packs/contoso-standards.yaml`; a copy of it with one rule's expression broken; the institution packs folder for macOS; any template. About an hour.],
  lab([Check the example pack from the command line, then the broken copy.],
    cmd: ```sh
bin/rubixd rules check examples/packs/contoso-standards.yaml examples/real-test/*.rbx; echo $?
bin/rubixd rules check /tmp/broken.yaml examples/real-test/01-network-only.rbx; echo $?
```,
    see: [Findings per diagram and `0`; then the load error and `1`.]),
  lab([Settings › Rule packs: add the `.yaml`, then a `.zip` holding it, then the broken one. Turn a pack off and remove it. Put a pack in `/Library/Application Support/Rubix/packs` and restart.],
    see: [Review changes at once; the broken pack shows its error and isn't kept; the institution pack is listed and can't be turned off.]),
  lab([Settings › Tags: set diagram tags and a required tag `Environment: dev, test, prod`. Leave it off a group; press Fix; then type a value not allowed.],
    see: [A Review error that blocks Deploy; Fix adds `dev`; `tags.value` on the bad value; Plan carries the tags.]),
  lab([Set a budget just under the estimate with your email, then just above; remove the email; save and reopen.],
    see: [Red and `cost.over-budget` with *Deploy over budget?*; amber and `cost.near-budget`; `cost.budget-no-alerts` without email; `metadata.budget` in the file.]),
  lab([Plan a template with a storage account and a share; turn *Allow access keys* on; switch the share between SMB and NFS; add a Log Analytics workspace, then a second.],
    see: [`azurerm ~> 4.81`, keys off and `storage_use_azuread = true`; `storage.shared-key-on`; `storage.smb-keeps-key` for SMB only; one diagnostic setting per resource; an error for the second workspace.]),
  lab([Open the storage pick lists and an old diagram with `"storage_class": "archive"`; open a VM's and a scale set's Advanced image fields and type a bad ID and a bad URN.],
    see: [Hot, Cool, Cold, RA-GZRS, TLS 1.2 only; the old diagram plans as Cold; each bad image value shows its message.]),
)
