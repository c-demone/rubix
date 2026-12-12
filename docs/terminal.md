# Terminal through Bastion

Open a shell on a deployed Linux VM from Rubix: **right-click the VM › Open terminal**. The
session opens in the deploy dock's **Terminal** tab. The VM needs no public IP and no SSH
port open to the internet: Rubix reaches it through the diagram's Azure Bastion.

## What it needs

- **Azure Bastion Standard or Premium with Native client on**, in the VM's virtual network
  or one peered with it. Basic and Developer only connect from the Azure portal; Rubix says
  so instead of opening a terminal.
- **A browser sign-in connection** for the diagram. Rubix opens the tunnel with that
  connection's own Azure CLI sign-in (`az network bastion tunnel`). The Azure CLI must be
  installed; its *bastion* extension installs itself the first time, which can take a
  minute.
- **Your SSH key**: the one the VM was deployed with. Rubix uses your SSH agent first
  (`ssh-add`), then an unencrypted key in `~/.ssh` (`id_ed25519`, `id_ecdsa`, `id_rsa`).
  It never asks for or stores a passphrase: put protected keys in the agent.
- **Port 22 from `AzureBastionSubnet`** allowed by the VM's NSGs.
- The signed-in identity needs **Reader** on the VM, its network card and the Bastion host.

Windows VMs connect with RDP: use Bastion in the Azure portal.

## How it works

```mermaid
flowchart LR
  ed["Rubix editor<br/><small>Terminal tab</small>"] <-- "keys and output" --> d["rubixd"]
  d -- "az network bastion tunnel<br/><small>127.0.0.1 only</small>" --> b["Azure Bastion"]
  b -- "SSH, port 22" --> vm["Your VM<br/><small>no public IP</small>"]
```

rubixd starts the tunnel on a random local port bound to 127.0.0.1, signs in over SSH
with Go's SSH client (no system `ssh` needed, so it works the same on macOS, Windows and
Linux), and relays the session to the editor. Your private key never leaves your machine.

- **Host keys** are trusted the first time you connect to a VM and shown in the terminal's
  title bar. If a VM's key changes later, Rubix refuses to connect: that can mean someone
  is in the middle. If you redeployed the VM, remove its line from
  `terminal-host-keys.json` in the Rubix data folder.
- **Disconnect** (or quitting Rubix) closes the SSH session and the tunnel. Sessions
  nobody uses for 30 minutes close by themselves.

## Cost

Bastion Standard is billed by the hour while it exists (about USD 0.29/h, plus a public
IP), whether or not a terminal is open. Deploy it for the session and destroy it after;
the live-test examples in `examples/real-test/` do that.

## Demo mode

In demo mode the terminal opens a simulated shell (try `hostname`, `whoami`, `uptime`,
`exit`), so the panel can be tried without Azure.
