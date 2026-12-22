// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R11", [The live core loop (session A)],
  materials: [The CA\$30 budget on the subscription; the browser sign-in connection with your SSH key; *Virtual Machine Administrator Login* for yourself (granted in 02's inspector); `examples/real-test/` 01 to 08; the Azure CLI. One afternoon; one file at a time, each destroyed before the next.],
  lab([For each file: File › Open, *Choose where this deploys* (your connection and subscription), Save, Review, Plan, Deploy.],
    see: [No Review errors; the boxes light up as Azure creates them.],
    record: [Minutes from Deploy to done, and the cost pill's hourly total.]),
  lab([After each Deploy, compare with Azure, then do that file's checks from appendix B.],
    cmd: ```sh
az resource list -g rg-rt-02 -o table
az ssh vm -n vm-rt-02 -g rg-rt-02                       # 02: Entra sign-in, no public IP
az vm run-command invoke -g rg-rt-03 -n vm-rt-03 --command-id RunShellScript \
  --scripts "nslookup strt03data.blob.core.windows.net"  # 03: a 10.42.x address
```,
    see: [Exactly the diagram's resources; the 02 and 03 checks as written; 04 through Bastion in the portal; 05 peerings *Connected*; 06 public access disabled.]),
  lab([On 02 and 03, check two connectivity answers against a real connection: from the VM, try a port the NSG allows and one it doesn't.],
    cmd: ```sh
nc -zv -w 3 <other VM's IP> 22
```,
    see: [The same answers Check connectivity gives in Rubix.],
    record: [Each pair: Rubix's answer and `nc`'s.]),
  lab([07: change the subscription to one your identity can't reach, then Plan and Deploy.],
    see: [Both stop at sign-in before anything runs.]),
  lab([01 in production: switch to Production and Deploy; try deleting the group in the portal. Then the change window: delete `snet-data`, Deploy, type the name, *Unlock, deploy, relock*. Then a change that fails, *Retry* and *Roll back…*.],
    see: [The `rubix-no-delete` lock and a refused delete; the subnet gone and the lock back; a new version and `change_window` in the deploy log; locks back after the failure.]),
  lab([01: make a dev copy, deploy it in a dev subscription (or the same one under another name), add a subnet, Promote, Deploy 01. Then set a USD 5 budget with your email and Deploy.],
    see: [Only the subnet added to 01; a `rubix-<name>` budget with 80% and 100% alerts in Cost Management.]),
  lab([Retire 01 (Development, type the name, Deploy), then Destroy every file. After each, check the group is gone.],
    cmd: ```sh
az group exists -n rg-rt-01   # false
az group list --query "[].name" -o tsv
```,
    see: [Data listed first in every Destroy; `false` for every group; no test group left.]),
  lab([The next morning: Cost Management › Cost analysis, grouped by resource group, for yesterday.],
    see: [Cents per group, within 25% or CA\$0.05 of the cost pill's hourly total times the hours each existed.],
    record: [Each group's cost next to the pill's prediction.]),
)
