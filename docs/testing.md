# Testing

Rubix is tested in tiers, from free and instant to real Azure. Every tier up to
tier 3 runs on every push and pull request, and none of them costs anything.

| Tier | Question | How | Where |
|---|---|---|---|
| 1 | Is the generated Terraform what we meant? | Go unit tests and golden files; `terraform validate` on the golden output | `backend` and `terraform-validate` jobs |
| 2 | Does every template plan? | `terraform test` with a mocked azurerm provider | `terraform-templates` job |
| 3 | Would Azure accept it, and is it free of known misconfigurations? | tflint with the azurerm ruleset, and Checkov | `static-checks` job |

Later tiers (the network model, preflight checks, an Azure emulator, read-only plans and
test deploys) are described in the roadmap.

## Running the tests locally

```sh
make test          # Go and frontend tests
make golden        # regenerate golden files after an intended compiler change
make price-check   # check every price name against Azure's live price list (free, reads only)
```

The price check needs the internet, so it isn't part of CI; run it before a release and
when an estimate shows *no price*. See [Costs](costs.md#checking-the-price-names).

## Static checks (tier 3)

The `static-checks` job compiles every template, plus the golden diagram, into
`tfout/<name>/` and runs two tools over the result:

- **tflint** (`.tflint.hcl`): Terraform's own recommended rules, plus the
  [azurerm ruleset](https://github.com/terraform-linters/tflint-ruleset-azurerm), which
  knows valid VM sizes, SKUs, regions and naming rules. Any finding fails the job.
- **Checkov** (`.checkov.yaml`): security and best-practice checks for Azure resources.
  Any finding fails the job unless its check is in the skip list.

To run them yourself:

```sh
mkdir -p tfout
(cd backend && RUBIX_EMIT_DIR="$PWD/../tfout" go test ./templates -run TestEmitForTerraformCI -count=1)

tflint --init --config .tflint.hcl
for d in tfout/*/; do tflint --chdir "$d" --config "$PWD/.tflint.hcl"; done

pip install checkov
checkov --directory tfout --framework terraform --config-file .checkov.yaml
```

### When Checkov finds something

Fix the generated code if the safe setting works for every diagram (for example TLS 1.2
on storage accounts, or no public network access on managed disks). If the fix needs a
resource Rubix can't create yet, or it's a choice that belongs to the diagram (storage
replication, for example), add the check to the skip list in `.checkov.yaml` with a
comment saying why and which release removes the need for it. When that release lands,
delete the line and fix the code.

## Live tests on a real subscription

Everything above is free. Deploying for real is done by hand, in short sessions, with the
small diagrams in
[`examples/real-test/`](https://github.com/c-demone/rubix/tree/master/examples/real-test):
its README lists what each file proves, what it costs per hour, what to check in the
portal and how to run the session (the Bastion terminal has a session of its own). CI
only checks that the files validate, compile and pass Review.
