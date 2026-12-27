# Writing rules

Review checks a diagram against **rules**. Each rule is a short expression that runs on
every resource of the types it applies to; when the expression is true, the rule fires
and its finding appears in the [Review panel](review.md).

Rules are written in **YAML**, with the check itself in
[CEL](https://cel.dev) (Common Expression Language), a small, sandboxed expression
language also used by Kubernetes and Google Cloud. Rubix's own rules are a YAML pack in
exactly the format described here
([`backend/rules/builtin.yaml`](https://github.com/c-demone/rubix/blob/master/backend/rules/builtin.yaml)),
so anything a built-in rule does, your own rule can do. Go adds the two things YAML
can't: the **functions** rules call and **one-click fixes**.

## A rule pack

![How one rule becomes a finding](assets/diagrams/rule-anatomy-light.svg#only-light)
![How one rule becomes a finding](assets/diagrams/rule-anatomy-dark.svg#only-dark)

```yaml
name: Contoso standards        # shown as the source of each finding
version: "1.2"
description: Rules every Contoso diagram must pass.

rules:
  - id: contoso.ssh-from-internet
    title: SSH reachable from the internet
    severity: error              # error | warning | info
    pillar: security             # reliability | security | cost | operations | performance
    applies_to: [compute.virtual_machine]
    when: reachable("internet", resource, 22)
    message: "{name} accepts SSH from the internet"
    hint: Allow SSH only from the corporate network (10.0.0.0/8).
```

| Field | Required | Meaning |
|---|---|---|
| `name` | yes | The pack's name. Findings show it as their source. |
| `version` | no | Shown with the pack in reports. |
| `id` | yes | Unique across every loaded pack. Lowercase words separated by dots: `net.ssh-from-internet`. |
| `title` | yes | Short name for lists and docs. |
| `severity` | yes | `error` blocks Plan and Deploy; `warning` and `info` don't. |
| `pillar` | yes | The Well-Architected pillar the finding is grouped under. |
| `applies_to` | no | Resource types to check. Leave it out to check every resource. |
| `when` | yes | The CEL expression. The rule fires when it is **true**. It must give true or false. |
| `message` | yes | The finding. `{name}`, `{type}`, `{id}` and `{region}` are filled in from the resource. |
| `hint` | no | How to fix it, shown under the message. |

Rubix refuses to load a pack with a mistake in it, and says where: an unknown key (so
`serverity:` isn't silently ignored), a bad id, severity or pillar, an unknown resource
type, a duplicate id, or an expression that doesn't compile, for example
`rule pack Contoso standards, rule contoso.ssh-from-internet: when: ERROR: <input>:1:12: …`.

Resource types:

| | |
|---|---|
| Management | `management.resource_group`, `management.log_analytics` |
| Compute | `compute.virtual_machine`, `compute.scale_set` |
| Network | `network.vpc`, `network.subnet`, `network.security_group`, `network.load_balancer`, `network.nat_gateway`, `network.route_table`, `network.firewall`, `network.bastion`, `network.private_endpoint`, `network.private_dns_zone`, `network.existing_vnet` |
| Storage | `storage.block`, `storage.object`, `storage.fileshare`, `storage.lustre` |
| Identity | `identity.managed_identity`, `identity.role_definition`, `identity.entra_principal` |
| Security | `security.key_vault` |

`network.vpc` is a virtual network, `storage.block` a managed disk and `storage.object` a storage account.

## CEL in five minutes

A `when` expression reads like a condition in most languages.

| You write | Meaning |
|---|---|
| `resource.name == "vm-login"` | equality; `!=`, `<`, `<=`, `>`, `>=` too |
| `a && b`, `a \|\| b`, `!a` | and, or, not |
| `resource.properties.size in ["Standard_D4s_v5", "Standard_D8s_v5"]` | membership in a list (or a key in a map) |
| `has(resource.properties.public_ip)` | the property is set |
| `resource.name.startsWith("vm-")` | also `endsWith`, `contains`, `matches("^vm-[a-z]+$")` (regular expression) |
| `size(resource.properties.ingress) > 10` | length of a list, map or string |
| `resource.properties.ingress.exists(r, r.cidr == "0.0.0.0/0")` | some item matches; `all(...)` every item, `exists_one(...)` exactly one |
| `cond ? a : b` | choose a value |

What it **can't** do: loop forever (a cost limit stops it), change anything, read files or
reach the network. It can only read the diagram and call the functions below.

### What a rule can read

- **`resource`** is the resource being checked, exactly as it appears in an `.rbx` file:
  `id`, `type`, `name`, `region`, `container_id`, `properties` (for example
  `properties.cidr_block`, `properties.size`, `properties.public_ip`,
  `properties.ingress`) and `canvas`.
- **`diagram`** is the whole diagram: `name`, `provider`, `region` and `resources`
  (every resource, in the same form).

Properties that aren't set are **missing**, not empty. Reading a missing one is an error,
so check with `has()` first:

```yaml
when: has(resource.properties.public_ip) && resource.properties.public_ip
```

A rule that errors while running doesn't stop Review: it shows as a warning saying
*Rule x couldn't be checked on vm-1: …*, so you can fix the expression.

### Functions

| Function | Returns | Meaning |
|---|---|---|
| `reachable(src, dst, port)` | bool | Can `src` reach `dst` on this TCP port? Uses the [network model](network-model.md): NSG rules, routes, public IPs and load balancers. |
| `reachable(src, dst, port, proto)` | bool | The same for `"tcp"`, `"udp"`, `"icmp"` or `"*"`. |
| `exposed(resource)` | bool | The internet can reach it on at least one port. |
| `protected(resource)` | bool | An NSG filters its traffic: for a VM, on its network interface or its subnet; for a subnet, its own. |
| `has_edge(resource, rel)` | bool | It has a drawn connection of that kind: `"protected_by"`, `"mounts"`, `"reads_from"`, `"routes_to"`, `"peered_with"`, `"writes_to"`, `"egress_via"`, `"routed_by"`, `"belongs_to"`, `"deployed_in"` and the others in a `.rbx` file's edges. A peering counts from both VNets, whichever way it was drawn. |
| `linked(resource, rel)` | list | The resources it connects to that way, each in the same form as `resource`. |
| `caf_prefix(type)` | string | Azure's naming prefix for a type (`"vm-"`, `"vnet-"`, …), or `""`. |
| `egress(resource)` | string | How a VM reaches the internet: `"virtual_appliance"` (a VM appliance or an Azure Firewall), `"none"`, `"nat_gateway"`, `"public_ip"` or `"default_outbound"`. |
| `next_hop(resource)` | bool | A route table sends traffic to this VM's fixed address (it's a virtual appliance). |
| `asymmetric(resource)` | bool | The internet reaches this VM or scale set directly (its public IP or a public load balancer), but its `0.0.0.0/0` route sends the replies through an appliance or firewall, or nowhere. A firewall DNAT rule doesn't count. |
| `subnet_bits(resource)` | int | Prefix length of the subnet a VM, scale set or Lustre file system sits in (24 for a /24), or 0. |
| `roles(resource)` | list of strings | Names of the roles it holds, including the ones *reads from* grants (`["Storage Blob Data Reader"]`). |
| `granted(resource)` | list of strings | Names of the roles granted on it (it's the scope), such as `["Virtual Machine User Login"]`. |
| `firewall_blocks(resource, names)` | list of strings | Of a list of domain names, the ones a VM can't reach on HTTPS because the Azure Firewall its traffic goes through doesn't allow them. An HTTPS application rule whose source covers the VM and whose names match (exactly, `*.suffix` or `*`) allows a name; so does a network rule allowing TCP 443 to every address. `[]` when its traffic doesn't go through a firewall in the diagram. |
| `entra_sign_in_names(resource)` | list of strings | The domain names a VM needs for Entra sign-in (they differ for Linux and Windows). |
| `has_identity(resource)` | bool | It has a system-assigned identity or uses a managed identity. |
| `linked_from(resource, relationship)` | list | The resources connected *to* it that way, e.g. the subnets an NSG protects. |
| `parent(resource)` | map | The box it sits in, such as a VM's subnet, with the same fields as `resource`; `{"type": ""}` at the top level. |

`src` and `dst` are a resource (`resource`, or one from `linked(...)` or
`diagram.resources`), a resource id (`"vm-login"`), or `"internet"`.

When a rule fires because a `reachable(...)` call was true, the finding shows the path the
traffic takes and the NSG rule that let it through.

### Examples

```yaml
# Every VM must be protected by an NSG.
when: '!has_edge(resource, "protected_by")'

# No NSG rule may open all ports to the internet.
applies_to: [network.security_group]
when: >-
  has(resource.properties.ingress) &&
  resource.properties.ingress.exists(r, r.cidr == "0.0.0.0/0" && r.from_port == 0 && r.to_port == 0)

# Only approved VM sizes.
applies_to: [compute.virtual_machine]
when: '!(resource.properties.size in ["Standard_B2s", "Standard_D2s_v5", "Standard_D4s_v5"])'

# Every VM that mounts a disk mounts a premium one.
applies_to: [compute.virtual_machine]
when: linked(resource, "mounts").exists(d, !has(d.properties.disk_type) || d.properties.disk_type != "premium")

# The login node must not reach the internet on SMTP.
when: resource.name == "vm-login" && reachable(resource, "internet", 25)
```

YAML tip: quote an expression that starts with `!` or contains `: `, or write it with
`>-` as above.

## A complete example pack

This is `examples/packs/contoso-standards.yaml`, a fictional company's standards. CI
loads it next to the built-in pack and checks that every rule fires where it should, so
you can copy it as a starting point.

```yaml title="examples/packs/contoso-standards.yaml"
--8<-- "examples/packs/contoso-standards.yaml"
```

## Testing a pack

`rubixd rules check` loads a pack next to the built-in one and, given diagrams, reviews
them and prints the pack's findings. It exits 1 if the pack doesn't load or a diagram has
an error from it, so it fits a pack repository's CI:

```console
$ rubixd rules check contoso-standards.yaml web.rbx hpc.rbx
Contoso standards 1.0: 7 rules load
web.rbx: error contoso.no-public-ip: vm-web has a public IP
web.rbx: warning contoso.egress-through-firewall: vm-web reaches the internet directly, not through the firewall
hpc.rbx: no findings from Contoso standards
```

On macOS `rubixd` is in the app: `/Applications/Rubix.app/Contents/Resources/rubixd`.
A GitHub Actions job for a repository of packs and test diagrams:

```yaml title=".github/workflows/packs.yml"
name: packs
on: [push, pull_request]
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.26" }
      - name: Build rubixd
        run: go install github.com/c-demone/rubix/backend/cmd/rubixd@latest
      - name: Check every pack against the test diagrams
        run: for p in packs/*.yaml; do rubixd rules check "$p" diagrams/*.rbx; done
```

## Adding a built-in rule

1. Add the rule to `backend/rules/builtin.yaml`.
2. Add a test in `backend/rules/rules_test.go` with a small diagram where it fires and
   one where it doesn't. `TestTemplatesHaveNoErrors` already checks that no shipped
   template trips an error-level rule.
3. Run `go test ./rules/...`.
4. Add a line to the CHANGELOG.

A test builds the smallest diagram that shows the problem, runs the engine and looks for
the finding by rule and resource, then checks the fixed diagram is clean:

```go title="backend/rules/doc_example_test.go"
--8<-- "backend/rules/doc_example_test.go:example"
```

## Adding a function (Go)

Functions live in `backend/rules/env.go`. Each one is declared with its argument and
result types, and bound to Go code that gets the current diagram through the engine's
state (`s.ix` for resources and edges, `s.net` for the network model):

```go
cel.Function("has_edge",
    cel.Overload("has_edge_dyn_string", []*cel.Type{cel.DynType, cel.StringType}, cel.BoolType,
        cel.BinaryBinding(func(r, rel ref.Val) ref.Val {
            list, err := s.linked(r, rel)
            if err != nil {
                return err
            }
            return types.Bool(len(list) > 0)
        }))),
```

- Give each overload a unique id (`name_argtypes`).
- Return `types.NewErr(...)` for bad input. The rule then shows as *couldn't be
  checked*, rather than firing or not.
- Keep functions **read-only** and quick: they run once per resource per rule.
- Document the function in the table above and add it to `TestFunctions`.

## Adding a fix (Go)

A finding can carry a **Fix** that the Review panel applies as one undoable edit. Fixes
are Go functions registered by rule id in `backend/rules/fixes.go`:

```go
var fixers = map[string]Fixer{
    "net.public-ip-on-compute": removePublicIP,
}

func removePublicIP(_ *ir.Diagram, _ *graph.Index, vm ir.Resource, _ *netmodel.Result) *review.Fix {
    return &review.Fix{
        Label: "Remove the public IP from " + vm.Name,
        Ops: []review.Op{
            {Op: "set", Resource: vm.ID, Path: "properties.public_ip"},     // no value: removes it
            {Op: "set", Resource: vm.ID, Path: "properties.public_ip_sku"},
        },
    }
}
```

An op either sets a field (`set`, with a path such as `properties.ingress[1].cidr` and
a value; no value removes the field) or removes a connection (`remove_edge`). Return
`nil` when there is no safe fix. A fix the user can't predict is worse than none.

## Adding your own packs

![Where Review's rules come from](assets/diagrams/rule-packs-light.svg#only-light)
![Where Review's rules come from](assets/diagrams/rule-packs-dark.svg#only-dark)

**Settings › Rule packs** lists every pack Review runs:

| Pack | Where it comes from | Can you turn it off? |
|---|---|---|
| **Rubix** | Built in | No |
| **Institution** packs | A folder your administrator manages | No |
| **Your** packs | Added with **Add pack…** | Yes, or remove them |

**Add pack…** takes a `.yaml` file, or a `.zip` with one in it. Rubix checks it before
keeping it, with the same checks as above, and also refuses a rule id that another pack
already uses. A pack that loads goes straight into Review, for every diagram. Your packs
are kept in `packs/` in Rubix's data folder (adding a pack with the same name replaces
it).

### Institution packs

To give everyone on a machine the same standards, an administrator puts pack files in:

| System | Folder |
|---|---|
| macOS | `/Library/Application Support/Rubix/packs` |
| Windows | `%ProgramData%\Rubix\packs` |
| Linux | `/etc/rubix/packs` |

or sets `RUBIX_PACKS_DIR` to another folder. Packs there are always on and can't be
removed or replaced from the app. Distribute them however you manage machines (Intune,
Jamf, a config-management tool, a synced folder from a git repository). Rubix reads the
folder when it starts.

A pack that stops loading (a file edited into a mistake) is skipped, and Settings shows it
with the reason; the other packs keep running.

### Sharing a pack

A pack is one YAML file, so it can live in a git repository and be reviewed like code.
Bump `version` when you change it: findings show the pack's name, and reports its version.

Coming later: fixes written in a pack (today a fix is Go code, see above), choosing packs
per diagram, and installing straight from a git repository.
