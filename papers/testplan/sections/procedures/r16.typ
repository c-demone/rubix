// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R16", [Azure CycleCloud (session F)],
  materials: [The *Azure CycleCloud* template as shipped; the CycleCloud image's Marketplace terms read on its offer page (accepting them is yours to do); the Azure CLI; a phone timer for two hours. One evening.],
  lab([Plan, then Deploy. Start the timer.],
    record: [Minutes until the server is up.]),
  lab([Open a tunnel to the server's web UI through Bastion and sign in to CycleCloud.],
    cmd: ```sh
az network bastion tunnel -n bas-cyclecloud -g rg-cyclecloud \
  --target-resource-id "$(az vm show -g rg-cyclecloud -n vm-cyclecloud --query id -o tsv)" \
  --resource-port 443 --port 8443
# then open https://localhost:8443
```,
    see: [The CycleCloud setup page; *Add Subscription* finds the managed identity; the locker works with `id-cyclecloud-locker`.]),
  lab([Create a small Slurm cluster in `snet-compute`: a `D2s_v5` scheduler and two `D2s_v5` Spot execute nodes. Start it and run one job.],
    cmd: ```sh
srun -N2 hostname
```,
    see: [Nodes start, reach the locker and the internet through NAT, and none has a public IP; the job prints two hostnames.],
    record: [Any role action CycleCloud says it lacks, word for word.]),
  lab([Terminate the cluster in CycleCloud, then Destroy in Rubix.],
    cmd: ```sh
az group exists -n rg-cyclecloud
az vm list --query "[].name" -o tsv
```,
    see: [Rubix removes only what it made; `false`, and no node VMs left.],
    record: [Whether leftover cluster VMs blocked the delete.]),
)
