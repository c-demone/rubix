# Testing

Rubix is tested in tiers, from free and instant to real Azure. Everything in this table runs on
every push and pull request, and none of it costs anything.

| Tier | Question | How | Where |
|---|---|---|---|
| 1 | Is the generated Terraform what we meant? | Go unit tests and golden files; `terraform validate` on the golden output | `backend` and `terraform-validate` jobs |
| 2 | Does every template plan, and let through only what it should? | Connectivity tests with the [network model](network-model.md), and `tofu test` and `terraform test` with a mocked azurerm provider | `terraform-templates` job |
| 3 | Does the app itself work? | `make smoke`: opens the app in Chrome in demo mode, works through the main screens with mouse and keyboard, and fails on any page error | `smoke` job |
| 4 | Would Azure accept it, and is it free of known misconfigurations? | tflint with the azurerm ruleset, and Checkov | `static-checks` job |

Before a release there is also a pass by hand, with live sessions on a real subscription. The
**test plan** booklet (`papers/testplan`, one of the PDFs on every release) has its procedures and
checklist; each pull request adds the checks it needs.

## Running the tests locally

```sh
make test          # Go and frontend tests
make golden        # regenerate golden files after an intended compiler change
make smoke         # the app in Chrome, demo mode (needs: pip install playwright)
make price-check   # check every price name against Azure's live price list (free, reads only)
make azure-enums   # regenerate the fixed pick lists (ARGS=4.82.0 after an azurerm bump)
```

The price check needs the internet, so it isn't part of CI; run it before a release and
when an estimate shows *no price*. See [Costs](costs.md#checking-the-price-names).

## Fixed pick lists and Azure's values

Lists like storage redundancy, access tier, Bastion SKU, firewall tier or disk SKU are
checked against what Azure accepts. `make azure-enums` clones (shallow, sparse) azurerm at
the pinned version and the go-azure-sdk release it uses, which Microsoft's
`azure-rest-api-specs` generate, and writes `backend/ir/azure_enums_gen.go`: every allowed
value, at the API version azurerm deploys with. It needs the internet, so it isn't part of CI.

`backend/ir/azure_enums.go` says, for each Azure value, how the inspector offers it (its
label, and Rubix's own value when it differs) or why it doesn't (*v2 accounts aren't built
by Rubix yet*, *azurerm 4.81 accepts only TLS1_2*). `TestAzureEnums` fails when:

- Azure has a value the file doesn't mention: offer it or skip it with a reason;
- the list offers a value Azure no longer accepts;
- a skip names a value Azure doesn't have.

Run it after every azurerm bump and decide the
new values in the same PR. To bind another list, add it to `sources` in
`backend/cmd/azure-enums/main.go` and to `azureChoices`, then use `azureOptions("key")` in
`backend/ir/fields.go`.

## Static checks (tier 4)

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
