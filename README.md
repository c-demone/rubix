# Rubix
<p align=center>
<img src="docs/assets/images/rubix-logo.png" />
</p>

Draw your architecture. See what it costs. Deploy it.

Rubix is a desktop app (Electron + React) with a Go backend that compiles a visual
diagram to Terraform and deploys it. Azure first; AWS and GCP plug in behind the same
interfaces.

```
backend/
  cmd/rubixd/      entry point; Electron starts it and waits for RUBIX_READY:<port>
  ir/              diagram schema + validation (provider-neutral)
  auth/            connections, auth methods per cloud, OS keychain, deploy preflight
  compiler/        Compiler interface; compiler/azure generates Terraform
  deploy/          run pipeline, Terraform -json progress events, redaction
  api/             loopback HTTP + SSE, token-guarded (stdlib only)
frontend/
  src/components/canvas/   React Flow nodes with Azure icons in the corner
  src/components/deploy/   the deploy dock (steps, progress bar, log)
  src/state/               Zustand stores
docs/              architecture, roadmap, auth design
```

```sh
make test      # backend (race) + frontend lint/build
make backend   # builds bin/rubixd
cd frontend && npm run dev
```

See [docs/auth.md](docs/auth.md) for how credentials and tenants are handled.
