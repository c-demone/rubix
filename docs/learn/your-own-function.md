---
hide:
  - navigation
  - toc
lesson:
  number: 9
  track: check
  about: >-
    For when a rule can't say what you need: write a function in Go, test it, and use it in a rule.
  card: For when a rule isn't enough. Takes some Go.
  picture: Review in Rubix showing the findings of a rule that uses the cidr_within function
  files:
    - examples/first-rule/test-cases.rbx
    - examples/first-rule/5-cidr-within.yaml
  read:
    Your first rule, part 2: first-rule.md#part-2-a-function-of-your-own
    "Rules, functions and fixes in Go": extending-rules.md
    Run from source: demo.md
---

# A function of your own

Rubix comes with about twenty [functions](../rules.md#functions), and most rules need nothing else. This lesson shows how
one of them, `cidr_within`, was made. You need some Go and the
[source code of Rubix](https://github.com/c-demone/rubix): a rule file can't bring a function along, which is what makes
rule files safe to share.

## The steps

**Why it was needed**

1. A rule could ask whether an address starts with `10.`, but a range isn't text. `10.0.0.0/7` starts with `10.`, and also
   lets in every address that starts with 11. The rule needed to ask: *is this range inside that one?*

**Write it, and test it**

2. Get the code: `git clone https://github.com/c-demone/rubix`, then `cd rubix/backend`.
3. Functions are in `backend/rules`. This one has its own file, `cidr.go`. It starts as ordinary Go:

    ```go title="backend/rules/cidr.go"
    --8<-- "backend/rules/cidr.go:logic"
    ```

4. Its test is next to it, in `cidr_test.go`: a range that's inside, one that's too wide, one that's somewhere else, and
   something that isn't an address.

    ```console
    $ go test ./rules -run TestWithin
    ok      github.com/c-demone/rubix/backend/rules
    ```

**Tell Rubix about it**

5. In the same file, say what rules will call it, what goes in and what comes out:

    ```go title="backend/rules/cidr.go"
    --8<-- "backend/rules/cidr.go:binding"
    ```

6. Add it to the list in `newEnv`, in `backend/rules/env.go`:

    ```go title="backend/rules/env.go"
    return cel.NewEnv(
        // ...
        cidrWithin(),
    ```

**Use it**

7. Build `rubixd` from your copy, and check a rule that calls the function:

    ```console
    $ go build -o ~/rubixd ./cmd/rubixd
    $ cd ../examples/first-rule
    $ ~/rubixd rules check 5-cidr-within.yaml test-cases.rbx
    ```

    The diagram has eleven security groups. It finds the six that are wrong.

8. On a Mac, `make app` in the `rubix` folder opens Rubix with your function in it. On Windows and Linux, see
   [Run from source](../demo.md). The Rubix you installed doesn't have your function, so a rule that calls it won't load
   there.
9. If it would help other people, add a row to the [functions table](../rules.md#functions), run `make test`, and open a
   pull request. Once it's in a release, every rule can use it.

## Your turn

Write `covers_port(from, to, port)`: is this port inside the range? In Rubix, 0 and 0 means every port. It would replace
three lines of the finished rule.

??? success "The answer"

    The Go, in a new file, `backend/rules/ports.go`:

    ```go
    package rules

    import (
        "cel.dev/cel-go/cel"
        "cel.dev/cel-go/common/types"
        "cel.dev/cel-go/common/types/ref"
    )

    func coversPort(from, to, port int64) bool {
        return (from == 0 && to == 0) || (from <= port && port <= to)
    }

    func coversPortFunction() cel.EnvOption {
        return cel.Function("covers_port",
            cel.Overload("covers_port_int_int_int",
                []*cel.Type{cel.IntType, cel.IntType, cel.IntType},
                cel.BoolType,
                cel.FunctionBinding(func(a ...ref.Val) ref.Val {
                    return types.Bool(coversPort(int64(a[0].(types.Int)), int64(a[1].(types.Int)), int64(a[2].(types.Int))))
                })))
    }
    ```

    Add `coversPortFunction(),` next to `cidrWithin(),`. In the rule, call it with
    `covers_port(r.from_port, r.to_port, 22)`.
