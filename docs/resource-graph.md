# Resource graph

Before writing Terraform, Rubix works out which resources must exist before others:
the **resource graph**. It lives in `backend/graph` and is used by the compiler today.
The Review rules, the network model, the impact view before Delete or Destroy, deploy
waves and auto-layout will build on it.

## What counts as a dependency

A resource needs another to exist first when:

| Why | Example | Where it comes from |
|---|---|---|
| It sits inside it | a subnet inside a VNet | `container_id`, for every type |
| It has a structural edge to it | a VM *deployed in* a subnet, a VNet *belongs to* a resource group | relationships marked `Structural` in `ir.Relationships`, for every type |
| Its generated code references it | a VM's network interface uses the NSG the VM is *protected by* | declared by the provider's compiler, per type |

Edges that only record intent, such as *reads from*, add no dependency until the
compiler emits something that uses them (role assignments arrive with batch C).

## Order

`graph.Build(diagram, specs).Order()` returns the resources so that each one comes after
everything it needs. It uses Kahn's algorithm, which takes time proportional to resources
plus links. When several resources are ready at once, the tie is broken by:

1. **rank**, declared per type (resource group 10, VNet 20, subnet 30, NSG 40, load
   balancer 50, VM 60, disk 70, storage account 80, file share 90),
2. then **name**,
3. then **id**.

So the same diagram always produces the same `main.tf`, whatever order the resources are
listed in the file. Terraform itself doesn't care about block order; a stable order
keeps `main.tf` readable and the golden tests meaningful.

## Loops

If resources need each other, `Order` returns a `*graph.CycleError` that names the loop:

```text
dependency loop: vnet-a belongs to vnet-b, which belongs to vnet-a
```

The compiler refuses to compile, and `POST /validate` reports the loop on every resource
in it, so each box's inspector shows it. Provider checks like this one run only once
`ir.Check` finds nothing else, so a half-built diagram isn't reported twice.

## Declaring dependencies for a new resource type

Each type registers its generator, rank and extra dependencies in the `init` of the file
that emits it. From `backend/compiler/azure/network.go`:

```go
func init() {
	register(ir.TypeSecurityGroup, 40, nil, plain((*compiler).genSecurityGroup))
	// The backend pool associations use the NICs of the VMs it routes to.
	register(ir.TypeLoadBalancer, 50, graph.Out(ir.RelRoutesTo), plain((*compiler).genLoadBalancer))
}
```

The helpers are:

| Helper | Meaning | Used by |
|---|---|---|
| `graph.Out(rel)` | needs the targets of its own `rel` edges | VM: `Out(RelProtectedBy)`; load balancer: `Out(RelRoutesTo)` |
| `graph.In(rel, why)` | needs the sources of `rel` edges pointing at it | disk: `In(RelMounts, "attaches to")` |
| `graph.All(a, b, …)` | several of the above | |
| a function `func(r ir.Resource, ix *graph.Index) []graph.Dep` | anything else | |

Only declare what the generated code references and that isn't already implied by the
container or a structural edge. Pick a rank between the types it usually sits between;
the gaps of 10 leave room. A test fails if a resource type has no emitter.

## Tests

- `backend/graph/graph_test.go`: ordering, tie-breaks, dependents, loops (including a
  resource that belongs to itself and two containers inside each other), plus property
  tests: 300 random acyclic diagrams sort with every resource after its dependencies and
  in the same order however they are listed, and 300 random loops are reported with
  every step a real dependency.
- `backend/compiler/azure`: the golden `main.tf`, loop errors from `Compile` and `Check`,
  and every type registered.
- `backend/api`: `POST /validate` reports a loop.
