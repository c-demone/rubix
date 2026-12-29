# Rules, functions and fixes in Go

Review's rules are written in YAML and CEL, and most need nothing else: see
[Writing rules](rules.md) for the format and [Your first rule](first-rule.md) for one built
from scratch. This page is about the Go side: how the engine runs a rule, and how to add a
built-in rule, a function for rules to call, or a one-click fix.

| You want to | Where | Go? |
|---|---|---|
| Check something for your team | [your own pack](rules.md#adding-your-own-packs) | no |
| Check something for everyone who uses Rubix | [`builtin.yaml`](#adding-a-built-in-rule) | only its test |
| Ask a question CEL can't | [a function](#adding-a-function) in `backend/rules` | yes |
| Offer a **Fix** button on a finding | [a fixer](#adding-a-fix) in `fixes.go` | yes |

A pack can't bring its own functions or fixes. That's on purpose: a pack is only text that
reads a diagram, so installing one is safe. A new function goes into Rubix itself, and every
pack can use it from the next release.

## How a rule runs

Everything is in `backend/rules`:

| File | What it does |
|---|---|
| `rules.go` | Reads a pack's YAML and checks its fields (`Parse`) |
| `engine.go` | Compiles every rule once (`New`), then runs them on a diagram (`Check`) |
| `env.go` | The CEL environment: the variables and functions a rule can use |
| `cidr.go` | `cidr_within`, the function built in [Your first rule](first-rule.md#part-2-a-function-of-your-own) |
| `fixes.go` | One-click fixes, by rule id |
| `packs.go` | Installed and institution packs |

1. **Load.** `Parse` refuses unknown keys, bad ids and unknown resource types.
2. **Compile.** `New` type-checks each `when` against the environment. A misspelt function or
   a wrong argument stops the pack here, with the position in the expression.
3. **Prepare.** For each diagram, `Check` builds the resource index, the network model and
   the list of role assignments, and puts them in `state`, where functions find them.
4. **Run.** Each rule runs on each resource it applies to. True makes a finding, with its
   fix and the network path if there is one. An error makes a warning that the rule
   *couldn't be checked*. A cost limit stops a rule that does too much work.

Review runs after every edit, so all of this happens many times a minute.

## Adding a built-in rule

1. Add the rule to `backend/rules/builtin.yaml`.
2. Add a test in `backend/rules/rules_test.go` with a small diagram where it fires and
   one where it doesn't. `TestTemplatesHaveNoErrors` already checks that no shipped
   template trips an error-level rule.
3. Add its row to the [built-in rules](review.md#built-in-rules) table; a test fails without it.
4. Run `go test ./rules/...` from `backend/`.
5. Add a line to the CHANGELOG.

A test builds the smallest diagram that shows the problem, runs the engine and looks for
the finding by rule and resource, then checks the fixed diagram is clean:

```go title="backend/rules/doc_example_test.go"
--8<-- "backend/rules/doc_example_test.go:example"
```

## Adding a function

Add one when a rule needs something CEL can't express (comparing address ranges), or
something that needs the whole diagram worked out (whether traffic gets through). If CEL can
do it in a line or two, write it in the rule instead.
[Your first rule, part 2](first-rule.md#part-2-a-function-of-your-own) builds one from
nothing, with its tests.

A function has a **declaration**, which CEL uses to check rules when they load, and a
**binding**, the Go code that runs. There are two kinds.

**It only needs its arguments.** Keep the logic in a plain Go function, and wrap it:

```go title="backend/rules/cidr.go"
--8<-- "backend/rules/cidr.go:binding"
```

**It needs the diagram.** Declare it in `newEnv` in `env.go`, where the binding can use the
engine's state:

```go title="backend/rules/env.go"
--8<-- "backend/rules/env.go:has-edge"
```

`s` holds what `Check` prepared for this diagram:

| | |
|---|---|
| `s.ix` | Resources and connections: `Resource(id)`, `Out(id, relationship)`, `In(id, relationship)` (see [Resource graph](resource-graph.md)) |
| `s.net` | The network model: `Reachable(...)`, `Protected(id)`, `EgressIP(id)` (see [Network model](network-model.md)) |
| `s.grants` | Role assignments, each with a principal, a role and a scope |
| `endpoint(v)` | A helper: turns an argument (a resource, an id or `"internet"`) into an id |
| `toMap(r)` | A helper: turns a resource into the form rules read |

### Types

| In a rule | Declare it as | In Go it arrives as |
|---|---|---|
| `"text"` | `cel.StringType` | `types.String` |
| `22` | `cel.IntType` | `types.Int` |
| `true` | `cel.BoolType` | `types.Bool` |
| a list of text | `cel.ListType(cel.StringType)` | `ref.Val`; convert it with `ConvertToNative` |
| `resource`, or anything read from it | `cel.DynType` | `ref.Val`; use `endpoint(v)` to get its id |

`DynType` means "checked when it runs". Everything inside `resource` is dynamic, so a rule
that passes the wrong thing from it loads, and then *couldn't be checked* when it runs. To
return a Go list or map, use `types.DefaultTypeAdapter.NativeToValue(...)`.

### Checklist

- Name it in lower case with underscores, and give each overload a unique id made of the
  name and its argument types (`cidr_within_string_string`).
- For bad input, return `types.NewErr(...)`: the rule then shows as *couldn't be checked*.
  Returning false would hide the mistake.
- Keep it **read-only** and quick: it runs for every resource, after every edit. Never call
  Azure or read a file.
- Return `[]string{}` rather than `nil` for an empty list, so `size(...)` works.
- Test the Go function on its own, then once through a rule (`TestFunctions`, or
  `cidr_test.go`).
- Add it to the comment above `newEnv` and to the
  [functions table](rules.md#functions). `TestEveryFunctionIsDocumented` fails without the
  table row.
- Add a line to the CHANGELOG.

## Adding a fix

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
            {Op: "set", Resource: vm.ID, Path: "properties.azure.public_ip_sku"},
        },
    }
}
```

An op either sets a field (`set`, with a path such as `properties.ingress[1].cidr` and
a value; no value removes the field) or removes a connection (`remove_edge`). Return
`nil` when there is no safe fix. A fix the user can't predict is worse than none.
