# Provider lock files

`tofu.terraform.lock.hcl` and `terraform.terraform.lock.hcl` pin the exact
provider builds (with hashes for macOS, Linux and Windows) that every run
uses, one per engine because each locks from its own registry. Rubix copies
the matching one into each run folder before `init`.

Regenerate them after changing `../versions.go`:

```sh
make lockfiles
```
