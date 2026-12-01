# Editing a diagram

## Select and inspect

Click a box to select it; the **inspector** opens on the right. Double-click works too.
Press **Esc** (or the ✕) to close it.

The inspector shows the fields Rubix can deploy for that resource. Required fields are
marked with `*`. Less common settings are under **Advanced**.

Problems are checked as you type and shown under the field, for example an address
range with host bits set or a disk with no size. The badge in the inspector header
counts the problems in the selected resource; **OK** means none.

Only settings that Rubix turns into Terraform are offered. Settings that need resources
Rubix cannot create yet (DDoS plans, Key Vault encryption, backup vaults, user-assigned
identities) appear once those resources are supported. Passwords are never stored in a
diagram.

### SSH keys

A Linux VM uses **the connection's key** by default, set per connection on the
[Connections](connections.md) page. Choose **A key for this VM only** to paste a different
public key for one VM.

### Network security group rules

Each rule has a name, allow/deny, protocol, ports and an address range:

- **Ports:** one port (`22`), a range (`8000-8100`), or `*` for any.
- **From / To:** where traffic comes from (inbound) or goes to (outbound), as a CIDR
  (`10.0.0.0/8`) or a single IP. `0.0.0.0/0` means the whole internet and is flagged.
- **Priority:** blank numbers the rules in order from 100. Azure checks rules from the
  lowest number up; the first match wins.

### Connections

The inspector lists the selected box's connections (for example *login-node protected by
nsg-mgmt*). The ✕ removes one.

## Undo and redo

Every change is one step you can undo: a field edit, removing a connection, or a whole
drag on the canvas. Typing in one field counts as one step.

| | macOS | Windows / Linux |
|---|---|---|
| Undo | ⌘Z | Ctrl+Z |
| Redo | ⇧⌘Z | Ctrl+Shift+Z or Ctrl+Y |

The undo and redo buttons in the top bar show what they will undo or redo. Inside the
inspector the shortcuts undo diagram changes too.
