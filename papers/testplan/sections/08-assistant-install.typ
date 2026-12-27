// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

== Assistant and install

Two tests on what reaches outside the app: models and agents in R8, and installers and
updates on three operating systems in R9.

#rtest("R8", [Assistant, agents and design doc], tiers: ("desk",), cost: "model tokens",
  question: [Do the Assistant (five providers), the MCP server, agents working on the open diagram and the design doc work with real models, and stay honest?],
  pass: [Every R8 box ticked; every proposal arrives as a change you accept or reject; no design doc keeps a number Rubix didn't compute; no key appears in a saved file.],
)[
  #part("Why")[The Assistant is the newest and least tested part of Rubix: built in three days,
  checked so far against a scripted model and the demo assistant. Real models make mistakes
  the scripted one doesn't.]
  #part("Setup")[Keys for Anthropic, OpenAI and Google, a GitHub token with Models read, and
  Ollama with a small local model. Claude Code and Claude Desktop for the agent checks.
  `RUBIX_EVAL_KEY` for `go run ./cmd/assistanteval`.]
  #part("Cost")[Token charges at each provider. This plan sets a cap rather than a
  prediction: a CA\$15 total limit across the providers' consoles #proposed, with the token
  footer read after each chat and written on the record sheet. Copilot through GitHub Models
  and Ollama cost nothing.]
]

#rtest("R9", [Install and update on three platforms], tiers: ("desk",), cost: "free",
  question: [Does each release artifact install, find its engine and keychain, and update itself (Windows and AppImage) or point to the download (macOS and .deb)?],
  pass: [Every R9 box ticked on all three platforms; an update keeps settings, connections and diagrams.],
)[
  #part("Why")[Nobody else will build Rubix from source. The first thing a new user meets is
  an unsigned installer and a security warning, so the install notes have to be right.]
  #part("Setup")[Two release candidates tagged in a row (`v0.9.0-rc.1`, then `-rc.2`), so the
  update has somewhere to go. The Windows and Linux machines from section 3.]
  #callout(kind: "note", title: [Tags are public])[
    A release candidate publishes a pre-release on GitHub. That's how the updater finds it,
    so it can't be avoided; delete the candidates' releases once v1.0.0 is out, if you like.
  ]
]
