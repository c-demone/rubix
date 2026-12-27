# Your first rule

This is a worked example: one Review rule, built from scratch, by someone who has never
written one. It gets things wrong on the way, because those are the mistakes you'll make
too, and ends with a rule you could use at work.

- **[Part 1](#part-1-the-rule)** needs only Rubix and a text editor.
- **[Part 2](#part-2-a-function-of-your-own)** adds a new function in Go, for when a rule
  can't say what you need. Skip it if you only write rules.

The files are in
[`examples/first-rule`](https://github.com/c-demone/rubix/tree/master/examples/first-rule),
one for each step. What each step prints is checked by a test, so it's what you'll see.

## What we're building

The company has a standard: **SSH only from the company network.** Its addresses all start
with 10 (written `10.0.0.0/8`). Rubix already has a rule for SSH open to the whole internet,
but it doesn't know about one supplier's range, or what your company's network is.

So we want Review to say this about a network security group (NSG):

> nsg-partner accepts SSH from outside the company network

## Part 1: the rule

### Step 1: look at what you're checking

A rule reads the diagram the way it's saved. Open any `.rbx` file in a text editor and find
an NSG:

```json
{
  "id": "nsg-partner",
  "type": "network.security_group",
  "name": "nsg-partner",
  "properties": {
    "ingress": [
      { "name": "ssh-partner", "protocol": "tcp",
        "from_port": 22, "to_port": 22, "cidr": "203.0.113.0/24" }
    ]
  }
}
```

Everything a rule can use is here. The NSG is `resource`, so its list of inbound rules is
`resource.properties.ingress`, and each one has a `cidr` (who may connect) and ports.

This is the step people skip. Reading the file first tells you the exact names to use.

### Step 2: make some test cases

Before writing the rule, decide what it has to get right. Our test diagram,
`test-cases.rbx`, has one NSG for each case:

| NSG | Its inbound rule | Should we hear about it? |
|---|---|---|
| `nsg-office` | SSH from `10.20.0.0/16` | no, that's the company |
| `nsg-web` | HTTPS from anywhere | no, not SSH |
| `nsg-new` | none yet | no |
| `nsg-deny` | **denies** SSH from anywhere | no |
| `nsg-vnet` | SSH from `VirtualNetwork` | no, that's inside |
| `nsg-open` | SSH from `0.0.0.0/0` | **yes** |
| `nsg-any-source` | SSH from `*` | **yes**, another way to write anywhere |
| `nsg-range` | ports 20 to 25 from anywhere | **yes**, 22 is in there |
| `nsg-all-ports` | every port from anywhere | **yes** |
| `nsg-partner` | SSH from `203.0.113.0/24` | **yes** |
| `nsg-nearly` | SSH from `10.0.0.0/7` | **yes**, it also covers addresses starting with 11 |

That's five to stay quiet about and six to catch. You can draw your own in Rubix and save it.

### Step 3: a first try

Save this as `1-first-try.yaml`:

```yaml title="1-first-try.yaml"
--8<-- "examples/first-rule/1-first-try.yaml"
```

Most of it is labels. `applies_to` says which boxes to look at. The work is in `when`: if
it's **true**, there's a problem. Read it from the inside out:

- `resource.properties.ingress` is the list of inbound rules.
- `.exists(r, ...)` asks "is there one, call it `r`, where this holds?"
- `r.cidr == "0.0.0.0/0" && r.to_port == 22` is what has to hold: open to anywhere, **and**
  port 22.

`>-` lets the expression take several lines, and saves you from YAML's rules about quotes.

Check it against the test cases. `rubixd` comes with the app
([where to find it](rules.md#testing-a-pack)):

```console
--8<-- "examples/first-rule/1-first-try.txt"
```

It works on `nsg-open`. It also shows two problems:

- `nsg-new` **couldn't be checked**. *No such key: ingress* means this NSG has no `ingress`
  at all. A setting nobody filled in isn't empty in the file; it's **missing**.
- `nsg-deny` is wrong. That rule **blocks** SSH.

### Step 4: ask before you read

`has(...)` asks whether something is there. Put it first:

```yaml title="2-has.yaml"
--8<-- "examples/first-rule/2-has.yaml:when"
```

`&&` stops at the first false, so with no `ingress` the second line never runs.

```console
--8<-- "examples/first-rule/2-has.txt"
```

You'll use `has()` in nearly every rule you write.

### Step 5: every way to say it

`nsg-deny`, `nsg-range` and `nsg-all-ports` are still wrong, because the same thing can be
written in more than one way. This version covers them:

```yaml title="3-every-form.yaml"
--8<-- "examples/first-rule/3-every-form.yaml:when"
```

It's longer, but it's only a list of conditions joined with `&&`. One line at a time:

| Line | In words |
|---|---|
| `!has(r.action) \|\| r.action != "deny"` | it allows traffic. A rule with no `action` allows, so `has()` again. |
| `r.protocol in ["tcp", "*"]` | SSH uses TCP; `*` is every protocol |
| `r.from_port == 0 && r.to_port == 0` | **0 and 0 means every port** in Rubix |
| `r.to_port == 22` | exactly port 22, or a range that ends there |
| `r.from_port > 0 && ... >= 22` | a range with 22 somewhere inside |
| `r.cidr == "0.0.0.0/0"` | from anywhere |

Keep the brackets around the three port lines. They're joined with `||` (or), and
without the brackets `&&` would grab the first and last of them.

```console
--8<-- "examples/first-rule/3-every-form.txt"
```

Better: `nsg-deny` is gone, and the two port cases are caught.

### Step 6: the real question

So far the rule only knows "anywhere". The standard says *outside the company network*. The
last line is the one to change. Company addresses start with `10.`, so:

```yaml title="4-text.yaml"
--8<-- "examples/first-rule/4-text.yaml:when"
```

```console
--8<-- "examples/first-rule/4-text.txt"
```

It found the supplier, and `nsg-any-source` too. But it's wrong twice:

- `nsg-vnet` is flagged. `VirtualNetwork` is Azure's name for "inside this network", and it
  doesn't start with `10.`.
- `nsg-nearly` is **missing**. `10.0.0.0/7` starts with `10.`, but the `/7` makes it twice as
  wide as the company's `/8`: it lets in every address starting with 11, too.

The second one is the dangerous kind, because the rule looks as if it works. An address range
is a set of numbers, and we're treating it as text.

### Step 7: use a function

CEL has no arithmetic for addresses. That's what Rubix's [functions](rules.md#functions) are
for, and `cidr_within(inner, outer)` answers exactly this: is every address in the first
range also in the second? With it, and a short list of the names Azure uses for "inside",
the rule is done:

```yaml title="5-cidr-within.yaml"
--8<-- "examples/first-rule/5-cidr-within.yaml"
```

```console
--8<-- "examples/first-rule/5-cidr-within.txt"
```

All six, and none of the five we wanted left alone.

### Step 8: put it in Rubix

1. Open **Settings › Rule packs**, choose **Add pack…** and pick `5-cidr-within.yaml`.
2. Open `test-cases.rbx`. The badge on the shield turns red.
3. Click the shield. Your findings are there, with **My first pack** as their source.

It now runs on every diagram you open. Because its severity is `error`, it also stops
Plan and Deploy; use `warning` while you're still trying a rule out. To share it with a team,
see [Adding your own packs](rules.md#adding-your-own-packs).

### When it doesn't work

| What you see | Why | What to do |
|---|---|---|
| `couldn't be checked … no such key` | The property isn't set on that resource | Ask first with `has(...)` |
| `Syntax error: token recognition error at: '= '` | One `=` instead of two | Compare with `==` |
| `undeclared reference to 'resorce' (did you mean 'resource'?)` | A misspelt variable or function | Fix the spelling; check the name in the [functions table](rules.md#functions) |
| `when (the CEL expression) is required`, but you wrote one | It starts with `!`, which means something else in YAML | Put it under `when: >-`, or in quotes |
| It loads and never fires | Often a misspelt property inside `has()`, which is simply false | Test on a diagram where it should fire |
| It fires on everything | An `\|\|` without brackets around it | Put brackets around the *or* part |

If a long expression misbehaves, cut it down to one condition, check it, and add the others
back one at a time.

## Part 2: a function of your own

`cidr_within` didn't exist until this example needed it. This is how it was made, and how
you'd make the next one. You need a little Go, and Rubix's
[source code](demo.md), because functions are part of Rubix itself: a pack can call one but
not bring one along.

To follow along, give yours another name, such as `my_cidr_within`.

### Step 1: decide the question

Write the call you wish you had, before any Go:

```yaml
cidr_within(r.cidr, "10.0.0.0/8")
```

That settles it: two pieces of text go in, true or false comes out. Keep it to one general
question. `cidr_within` suits any range and any rule; `ssh_from_company` would suit only this
one.

### Step 2: answer it in plain Go

Forget CEL for now, and write an ordinary function. Go's `net/netip` package already
understands address ranges:

```go title="backend/rules/cidr.go"
--8<-- "backend/rules/cidr.go:logic"
```

The last line of `within` is the whole idea. In `/8` and `/7`, a **bigger** number is a
**smaller** range. So one range is inside another when its number is at least as big, and it
starts inside.

### Step 3: test it

The cases are the ones from part 1, plus the edges: the same range, a single address, and
something that isn't an address:

```go title="backend/rules/cidr_test.go"
--8<-- "backend/rules/cidr_test.go:test"
```

```console
$ cd backend
$ go test ./rules -run TestWithin
ok      github.com/c-demone/rubix/backend/rules
```

Testing it here is much easier than through a rule and a diagram.

### Step 4: introduce it to CEL

CEL has to know the function's name, what it takes and what it gives back. Then it needs the
Go to run:

```go title="backend/rules/cidr.go"
--8<-- "backend/rules/cidr.go:binding"
```

| Word | Meaning |
|---|---|
| `cel.Function` | The name rules use |
| `cel.Overload` | One way to call it: a unique id, the types it takes, the type it gives. A function can have several, as `reachable` does with 3 or 4 arguments. |
| `cel.BinaryBinding` | The Go to run, for two arguments. `UnaryBinding` is for one, `FunctionBinding` for three or more. |
| `ref.Val` | Any CEL value. `inner.(types.String)` gets the text out; it's safe because the overload only accepts text. |
| `types.NewErr` | "I can't answer": the rule shows as *couldn't be checked*, with this message |

Why an error and not false? A typo such as `10.0.0/8` in a rule should be noticed. If it
quietly gave false, the rule would be wrong and nobody would know.

Last, add it to the list in `newEnv`, in `backend/rules/env.go`:

```go
return cel.NewEnv(
    // ...
    cidrWithin(),
```

### Step 5: use it

Build `rubixd`, and run the rule from part 1 with it:

```console
$ go build -o /tmp/rubixd ./cmd/rubixd
$ cd ../examples/first-rule
$ /tmp/rubixd rules check 5-cidr-within.yaml test-cases.rbx
```

You get the six findings from step 7. If you see *undeclared reference to 'cidr_within'*,
the pack is being checked by an older `rubixd`: the one in your installed app, for example.

### Step 6: finish the job

1. Add a row to the [functions table](rules.md#functions). A test fails until you do.
2. Run every test with `make test`.
3. Add a line to the CHANGELOG and open a pull request.

Functions that need to look at the rest of the diagram, such as "which subnet is this VM
in?", work the same way with one more ingredient. See
[Adding a function](extending-rules.md#adding-a-function).

## Try it yourself

Change the finished rule, one step at a time, and check it after each:

1. Make it about **RDP** (port 3389) as well as SSH.
2. Allow a second office, `172.20.0.0/16`.
3. Write a new rule, from scratch: every **subnet** must be inside `10.0.0.0/8`. A subnet's
   type is `network.subnet`, and its range is `cidr_block`.

??? success "Answer to 3"

    ```yaml
    applies_to: [network.subnet]
    when: >-
      has(resource.properties.cidr_block) &&
      !cidr_within(resource.properties.cidr_block, "10.0.0.0/8")
    ```
