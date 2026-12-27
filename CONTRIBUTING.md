# Contributing

Thanks for helping. Rubix is AGPL-3.0; by contributing you agree your work is released
under the same licence.

## Before you start

For anything bigger than a small fix, open an issue first so we can agree on the approach
— especially new Azure services (use the *New Azure service* form) and Review rules.

## Working on Rubix

Setup, `make` targets, demo mode and the docs tooling are in
[Run from source](https://c-demone.github.io/rubix/demo/). The short version:

```sh
make test        # backend and frontend tests
make demo        # rubixd in demo mode (no Azure needed)
make golden      # after an intended compiler change
make diagrams    # after changing scripts/docs-diagrams/make.py
make docs        # preview the docs site
```

The architecture, and where things live, is in
[Architecture](https://c-demone.github.io/rubix/architecture/). Adding a rule:
[Your first rule](https://c-demone.github.io/rubix/first-rule/), then
[Rules, functions and fixes in Go](https://c-demone.github.io/rubix/extending-rules/).

## Pull requests

- One feature or fix per PR, against `master`.
- Tests for what changed; CI must be green (Go, TypeScript, both engines, Checkov, docs).
- A CHANGELOG line under *Unreleased*, and the docs page for what you changed.
- Keep the canvas uncluttered: detail belongs in the inspector, not on boxes.
- Never commit secrets, state files or `.rbx` files from real subscriptions.
