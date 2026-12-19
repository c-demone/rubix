# Using Rubix with your AI agent

Rubix includes an MCP server, so an AI agent such as Claude Code, Claude Desktop, VS Code with
Copilot or Cursor can read your diagrams and answer questions about them with Rubix's own checks.
Your agent can ask what's in a diagram, whether it's valid, what Review finds, what Terraform it
compiles to, and whether traffic gets from one box to another.

With Rubix open, the agent works on **the diagram you have open**, including unsaved edits, and
can **propose changes**. A proposal appears on the canvas for you to accept or reject. Accepting
applies it as one edit, so **Undo** takes it back. Every other tool only reads. Nothing is ever
deployed or sent to Azure, and the agent never gets your Azure sign-in.

## Set it up

The server is `rubixd mcp`, which talks to the agent over stdin and stdout. Point your agent at
the `rubixd` inside the app:

| System | Path |
|---|---|
| macOS | `/Applications/Rubix.app/Contents/Resources/rubixd` |
| Windows | `%LOCALAPPDATA%\Programs\Rubix\resources\rubixd.exe` (or the folder you picked when installing) |
| Linux (.deb) | `/opt/Rubix/resources/rubixd` |

The AppImage has no fixed path: copy `rubixd` out of it first (`./Rubix.AppImage --appimage-extract`, then `squashfs-root/resources/rubixd`).

=== "Claude Code"

    ```sh
    claude mcp add rubix -- /Applications/Rubix.app/Contents/Resources/rubixd mcp
    ```

=== "Claude Desktop, Cursor"

    ```json title="claude_desktop_config.json (or .cursor/mcp.json)"
    {
      "mcpServers": {
        "rubix": {
          "command": "/Applications/Rubix.app/Contents/Resources/rubixd",
          "args": ["mcp"]
        }
      }
    }
    ```

=== "VS Code"

    ```json title=".vscode/mcp.json"
    {
      "servers": {
        "rubix": {
          "type": "stdio",
          "command": "/Applications/Rubix.app/Contents/Resources/rubixd",
          "args": ["mcp"]
        }
      }
    }
    ```

Review uses the same rule packs as the app: the ones installed in Settings › Rule packs and your
organisation's folder. `--data-dir` points it at another Rubix data folder.

## Agents in the app

While an agent is connected, a small chip at the canvas's top-right says so, for example
*Claude Code connected*. When it proposes a change, a card appears at the top of the canvas with:

- its summary, in the agent's words
- what it adds (**+**), removes (**−**) and changes (**~**), and how many connections change
- what Review finds in the proposed version

**Accept** applies it. **Reject…** lets you say why (optional); the agent reads your note and can
try again. Rubix checks every proposal before you see it, so an invalid diagram is sent back to
the agent and never shown. A proposal goes stale if you open another diagram, and an agent's newer
proposal replaces its older one.

`rubixd mcp` finds the running app through `agent.json` in Rubix's data folder. That file is
readable only by you, and its token opens the agent routes only, not the rest of rubixd. If Rubix
isn't open, the tools still work on files and templates.

## Teach your agent Rubix (optional)

[`examples/agent/rubix/SKILL.md`](https://github.com/c-demone/rubix/blob/master/examples/agent/rubix/SKILL.md)
is a skill that explains the diagram format and how to work with these tools. For Claude Code,
copy the `rubix` folder to `~/.claude/skills/`. Other agents can take the same text as
instructions.

## Tools

| Tool | What it answers |
|---|---|
| `describe_ir` | The diagram format: every resource type, its fields (allowed values, defaults) and the relationships between types. Agents should read this first. |
| `list_templates` | The templates that ship with Rubix. Any tool below takes `template` (an id) instead of `path`. |
| `read_diagram` | A diagram's name, region, environment, resources (id, type, name, container) and connections. |
| `validate` | Problems that stop it compiling, each on a resource or edge field. |
| `review` | What the Review panel shows: findings from the built-in rules and your packs, with severity, resource and hint. |
| `compile` | The HCL files Rubix would write, by file name. OpenTofu and Terraform run the same files. |
| `check_connectivity` | Whether traffic gets from `source` to `target` on a `port`, why, the NSG rule that decided it, and the path. The same as *Check connectivity* on the canvas. |
| `open_diagram` | The whole diagram open in Rubix, as JSON. Tools above use it when given no `path` or `template`. |
| `propose_change` | A new version of the open diagram plus a summary, checked and shown in the app for you to accept or reject. |
| `proposal_status` | Pending, accepted, rejected (with your note) or stale. |

## Things to ask

- *"Review ~/Rubix/hpc.rbx and explain the errors in plain words."*
- *"Can the compute nodes in hpc.rbx reach the login node on port 22? What decides it?"*
- *"Show me the Terraform for the Key Vault in web.rbx."*
- *"Which templates would suit a small web app?"*
- *"Add a second login node to the open diagram, behind the same NSG."* (You'll see the proposal.)
- *"Review the open diagram and propose fixes for the tag errors."*

## How it works

Each request is one line of JSON-RPC 2.0 on stdin, and each answer is one line on stdout (MCP's
stdio transport, revision 2025-06-18). Logs go to stderr. A tool's own failure, such as a missing
file or an unknown template, comes back as a tool error with a message the agent can act on, not
as a protocol error.

```json
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"check_connectivity",
 "arguments":{"path":"hpc.rbx","source":"vm-c1","target":"vm-login","port":22}}}
```

```json
{"allowed": true, "reason": "…", "rule": "nsg-mgmt rule ssh (100)",
 "path": [{"id": "vm-c1", "name": "vm-c1", "note": "…"}, {"id": "vm-login", "name": "vm-login", "note": ""}]}
```
