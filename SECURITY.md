# Security

Rubix deploys infrastructure with your Azure credentials and keeps state that holds
secrets, so security problems matter. Thank you for reporting them.

## Reporting a vulnerability

**Please don't open a public issue.** Use GitHub's private reporting:
[Security › Report a vulnerability](https://github.com/c-demone/rubix/security/advisories/new).

Include what you found, how to reproduce it, and what it lets someone do. You'll get a
reply within a week; a fix goes out as a patch release, and you're credited in the advisory
if you'd like.

## What's in scope

- rubixd: its local API (127.0.0.1, per-launch token), the per-run state backend, the
  terminal, and anything that could leak credentials, tokens or state.
- State encryption (format and keys: [Where state lives](https://c-demone.github.io/rubix/state/)).
- Generated OpenTofu/Terraform that weakens a resource against what the diagram says.
- The Electron app: anything a web page or a diagram file could use to run code.
- Release artifacts and the update path.

## Supported versions

Fixes go into the latest release. Before 1.0, only the newest 0.x release is supported.
