# Using Rubix with your AI agent

Rubix includes an MCP server, so an AI agent such as Claude Code, Claude Desktop, VS Code with
Copilot or Cursor can read your diagrams and answer questions about them with Rubix's own checks.
Your agent can ask what's in a diagram, whether it's valid, what Review finds, what Terraform it
compiles to, and whether traffic gets from one box to another.

**Every tool is read-only.** Each one reads the `.rbx` file you name (or a template that ships with
Rubix) when it's called. Nothing is changed, deployed or sent to Azure, and no Azure sign-in is
used. Having the agent propose changes for you to accept or reject in the app is coming in the
next release.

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

## Tools

| Tool | What it answers |
|---|---|
| `describe_ir` | The diagram format: every resource type, its fields (allowed values, defaults) and the relationships between types. Agents should read this first. |
| `list_templates` | The templates that ship with Rubix. Any tool below takes `template` (an id) instead of `path`. |
| `read_diagram` | A diagram's name, region, environment, resources (id, type, name, container) and connections. |
| `validate` | Problems that stop it compiling, each on a resource or edge field. |
| `review` | What the Review panel shows: findings from the built-in rules and your packs, with severity, resource and hint. |
| `compile` | The Terraform (OpenTofu) files Rubix would write, by file name. |
| `check_connectivity` | Whether traffic gets from `source` to `target` on a `port`, why, the NSG rule that decided it, and the path. The same as *Check connectivity* on the canvas. |

## Things to ask

- *"Review ~/Rubix/hpc.rbx and explain the errors in plain words."*
- *"Can the compute nodes in hpc.rbx reach the login node on port 22? What decides it?"*
- *"Show me the Terraform for the Key Vault in web.rbx."*
- *"Which templates would suit a small web app, and what does each one cost to change?"*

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
