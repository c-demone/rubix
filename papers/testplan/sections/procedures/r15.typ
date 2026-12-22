// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R15", [Secure HPC landing zone (session E)],
  materials: [The *Secure HPC landing zone* template as shipped; your SSH key on the connection; a phone timer for 80 minutes; nothing else planned for the evening. 90 minutes from Deploy to Destroy.],
  lab([Open the template before deploying.],
    see: [Hub and spoke laid out sensibly; Review clean; a cost pill around USD 1,850 a month.],
    record: [The pill's hourly total, for the next morning's comparison.]),
  lab([Plan, then Deploy. Start the timer.],
    record: [Minutes until the firewall and Bastion are ready.]),
  lab([Open a terminal on `vm-hpc-login` through the hub's Bastion, over the peering. From it, test the firewall and the private names.],
    cmd: ```sh
curl -sI https://archive.ubuntu.com | head -1    # allowed
curl -m 10 -sI http://example.com                # blocked
nslookup <vault>.vault.azure.net                  # 10.x
nslookup <account>.blob.core.windows.net          # 10.x
```,
    see: [Ubuntu answers; example.com times out; both names resolve to private addresses.]),
  lab([Check one connectivity answer from Rubix against the login node.],
    cmd: ```sh
nc -zv -w 3 <slurm controller IP> 6817
```,
    see: [The same answer as Check connectivity.]),
  lab([Destroy, before the timer rings.],
    cmd: ```sh
az group exists -n rg-hpc-hub; az group exists -n rg-hpc-spoke   # false false
```,
    record: [The time Destroy finished, and the next morning's cost by group.]),
)
