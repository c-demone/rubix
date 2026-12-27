// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R4", [Private networks and connectivity],
  materials: [Demo mode; the HPC cluster template; a scratch diagram with a VNet, a subnet with a VM, a storage account and a key vault. About ninety minutes.],
  lab([Drop Azure Bastion on the VNet; undo; add it again from the VNet inspector. Try Developer outside the VNet, Native client on Basic and a second Bastion. Try to drag a VM into `AzureBastionSubnet`.],
    see: [A /26 `AzureBastionSubnet` with Bastion inside, removed by one undo; each wrong choice is an error with its reason; the VM snaps back.]),
  lab([Attach an NSG to `AzureBastionSubnet` and press Fix. Type a service tag correctly, then with a typo.],
    see: [`bas.nsg-rules` clears after Fix with the five service tags; the typo is refused with the list.]),
  lab([On the HPC template, hover and click the endpoint icon and the storage badge. Add a `file` endpoint to the storage account, then undo. Make the key vault private with no endpoint, then add one. Use the endpoint inspector's Add zone and Link zone.],
    see: [Each check on the list behaves as written; Plan shows the endpoint, zone, link and `public_network_access_enabled = false`.]),
  lab([Right-click a compute VM › Check connectivity… to `vm-login` on 22. Then the internet to `vm-login` on 22, a load balancer from the internet, ⇄, ICMP.],
    see: [Allowed through `nsg-mgmt` rule `ssh`, path outlined green; the internet blocked (no public IP).],
    record: [Every pair you try and its answer. R11 and R15 repeat some of them with `nc` on real VMs.]),
  lab([With the panel open, edit the NSG rule so SSH is denied; then Esc.],
    see: [The answer and the line colour change at once; Esc clears the path.]),
  lab([Add Bastion Standard with Native client and open a terminal on the VM; then try Basic, Native client off, a Windows VM and no Bastion.],
    see: [A simulated shell (`hostname`, `whoami`, `exit`); in the other four cases a message saying why.]),
)
