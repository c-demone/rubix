// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R8", [Assistant, agents and design doc],
  materials: [Spending limits set in each provider's console (CA\$15 in total); keys for Anthropic, OpenAI and Google; a GitHub token with Models read; Ollama with a small model; Claude Code and Claude Desktop; Microsoft Word. About three hours, spread over evenings.],
  lab([Settings › Assistant: save each provider's key, then a wrong key, then delete one.],
    see: ["Key saved"; "refused the key"; the deleted key gone from the keychain (Keychain Access); an old Ollama setting shown as Local model.]),
  lab([For each provider in turn, open the HPC template and ask it to review the diagram and suggest one small change. Accept it, undo it, then reject one with a note.],
    see: [Steps appear live; Stop works; the proposal card on the canvas; the note reaches the model on the next turn.],
    record: [Per provider: worked or not, and the token footer's count.]),
  lab([With each real provider, ask "Build a small web app…" and "Build a Slurm cluster…". Then use Review › Explain on an error, a warning and a note, and ask for prices, sizes and "what would my last plan change?".],
    see: [Each build ends in a proposal with no Review errors and no overlaps; ↺ drafts shown; `estimate_cost` matches the pill; `live_options` lists only allowed sizes.],
    record: [Drafts per build, and tokens.]),
  lab([Run the eval set against each provider.],
    cmd: ```sh
cd backend && RUBIX_EVAL_KEY=… go run ./cmd/assistanteval -provider anthropic -v
```,
    record: [Pass or fail, drafts and tokens per provider.]),
  lab([Add Rubix to Claude Code from the installed app, with Rubix open; copy the skill; ask Claude Code to review a file and to add a node to the open diagram. Then open another diagram, then quit Rubix.],
    cmd: ```sh
claude mcp add rubix -- "/Applications/Rubix.app/Contents/Resources/rubixd" mcp
cp -R examples/agent/rubix ~/.claude/skills/
```,
    see: [The connected chip; a proposal card with +/~ lines and Review counts; the card goes when the diagram changes; tools say Rubix isn't open after quitting.]),
  lab([Repeat the configuration in Claude Desktop and VS Code exactly as *Using Rubix with your AI agent* writes it.],
    see: [Both connect with the paths as written.]),
  lab([File › Write Design Doc… on a drawn diagram, a `.rbx` and an Assistant build; save PDF, Word and the Markdown zip.],
    see: [The picture with icons and every section; A4 PDF; Word opens without repair; the zip renders on GitHub; "Left out N sentences" when a number was invented.]),
  lab([Chat on two diagrams, quit and reopen; reopen and delete an earlier chat from the clock; set *Keep chats for* to 1 day.],
    see: [Each diagram reopens with its own chat; chats older than a day go when you leave the field; no key in `chats/`.]),
)
