// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R12", [Terminal through Bastion (session B)],
  materials: [`09-bastion-terminal.rbx`; the Azure CLI on the Mac; your private key in `ssh-agent` or unencrypted in `~/.ssh`; a phone timer. One hour, on its own.],
  lab([Open 09, choose the subscription, Plan, Deploy. Start the timer for 50 minutes.],
    record: [Minutes until Bastion is ready (about ten is normal).]),
  lab([Right-click `vm-rt-09` › Open terminal.],
    see: [The first time, the CLI adds its bastion extension; then `azureuser@vm-rt-09` and the VM's host key in the Terminal tab.]),
  lab([Run three commands in the terminal.],
    cmd: ```sh
hostname; df -h; curl -I https://www.microsoft.com
```,
    see: [The VM's name, its disks, and an HTTP answer through the NAT.]),
  lab([Baseline: reach the same VM from the Mac without Rubix.],
    cmd: ```sh
az network bastion ssh -n bas-rt-09 -g rg-rt-09 --target-resource-id "$(az vm show -g rg-rt-09 -n vm-rt-09 --query id -o tsv)" \
  --auth-type ssh-key --username azureuser --ssh-key ~/.ssh/id_ed25519
```,
    see: [A shell on the same VM.]),
  lab([Disconnect in Rubix, then Destroy, before the timer rings.],
    cmd: ```sh
az group exists -n rg-rt-09   # false
```,
    record: [The time Destroy finished.]),
)
