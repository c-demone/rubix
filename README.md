# Rubix
<p align=center>
<img src="docs/assets/images/rubix-logo.png" />
</p>

<p align=center>
<a href="https://github.com/c-demone/rubix/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/c-demone/rubix/actions/workflows/ci.yml/badge.svg?branch=master"></a>
<a href="https://c-demone.github.io/rubix/"><img alt="Docs" src="https://github.com/c-demone/rubix/actions/workflows/docs.yml/badge.svg?branch=master"></a>
<a href="https://github.com/c-demone/rubix/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/c-demone/rubix?include_prereleases&sort=semver"></a>
<img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/c-demone/rubix?filename=backend%2Fgo.mod">
<img alt="Platforms" src="https://img.shields.io/badge/platforms-macOS%20%7C%20Windows%20%7C%20Linux-0078d4">
<a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-AGPL--3.0-c0392b"></a>
</p>

Draw your architecture. See what it costs. Deploy it.

**Documentation: [c-demone.github.io/rubix](https://c-demone.github.io/rubix/)**

Rubix is a desktop app (Electron + React) with a Go backend that compiles a visual
diagram to Terraform code and deploys it with OpenTofu. It reviews the design as you draw, prices
it, and has an Assistant that proposes changes for you to accept. Azure first; AWS and GCP plug in
behind the same interfaces.

```
backend/
  cmd/rubixd/      entry point; Electron starts it and waits for RUBIX_READY:<port>
  ir/              diagram schema + validation (provider-neutral)
  auth/            connections, auth methods per cloud, OS keychain, deploy preflight
  compiler/        Compiler interface; compiler/azure generates Terraform code
  rules/ netmodel/ Review: the rule engine, and the network model it asks
  pricing/ spend/  the estimate, and what Azure has billed
  assistant/ mcp/  the built-in Assistant, and the MCP server for other agents
  deploy/ state/   run pipeline, progress events, redaction; encrypted state
  api/             loopback HTTP + SSE, token-guarded (stdlib only)
frontend/
  src/components/canvas/   the diagram: boxes, containers and lines (React Flow)
  src/components/deploy/   the deploy dock (steps, progress bar, log)
  src/components/shell/    nav rail, theme toggle, shared glass styles and motion
  src/pages/               full pages reached from the rail (Costs, Deployments, Connections)
  src/state/               Zustand stores
docs/              the docs site: user guide and developer guide
papers/            the PDF guides and the test plan (Typst)
```

```sh
make test      # backend (race) + frontend lint/tests/build
make docs      # preview the docs site (pip install -r docs/requirements.txt)
make backend   # builds bin/rubixd
cd frontend && npm run dev
```

`make demo` runs the backend in demo mode, with no Azure account. See
[Run from source](docs/demo.md) and [Architecture](docs/architecture.md).

## Install

Download the latest build for your platform from the
[Download page](https://c-demone.github.io/rubix/download/): a `.dmg` for macOS (Apple
silicon), an `.exe` installer for Windows, or an `.AppImage` / `.deb` for Linux.
Builds are not code-signed yet, so macOS and Windows ask you to confirm the
[first launch](https://c-demone.github.io/rubix/install/#first-launch).

## Releasing

Versions follow [semver](https://semver.org). Update [CHANGELOG.md](CHANGELOG.md), then:

```sh
git tag v1.2.0 && git push origin v1.2.0   # v1.2.0-rc.1 publishes a pre-release
```

The `release` workflow runs the full CI suite, builds the app on macOS, Windows and
Linux with the version baked in (`rubixd --version`), and publishes a GitHub Release
with the installers, standalone `rubixd` archives and SHA-256 checksums. It then attaches the
PDF guides and rebuilds the docs site, so the Download page offers the new version.

## License

Rubix is open source under the [GNU Affero General Public License v3.0](LICENSE)
(AGPL-3.0-only).
