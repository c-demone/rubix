// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

== Operate and the engine

v0.7 made Rubix safe for live systems and v0.8 changed how it runs the engine and keeps
state. R6 checks the first in demo mode; R7 needs a real deploy, but of a diagram that costs
nothing.

#rtest("R6", [Operate, in demo mode], tiers: ("desk",), cost: "free",
  question: [Do diagram targets, production environments, safer Destroy, deployed versions, rollback, dev copies, Promote, the Deployments page and Copy Diagnostics behave as documented?],
  pass: [Every R6 box ticked; no step can deploy into a subscription other than the diagram's own; no step makes a production diagram destroyable without typing its name.],
)[
  #part("Why")[These are the features that protect a live system. They're also the hardest to
  test live without risk, which is why demo mode simulates three subscriptions.]
  #part("Setup")[Demo mode with the demo connection; two saved diagrams; a template to deploy
  and version; Settings › *Deployed versions kept* set to 2 for one check.]
]

#rtest("R7", [Engine, lock files and state on this computer], tiers: ("live",), session: "0", cost: "free",
  question: [Does Rubix find and run OpenTofu (and Terraform), install exactly the pinned providers, encrypt every state, and recover from a cancelled run?],
  pass: [Every R7 box ticked; no file under the data folder holds a readable secret; `az group exists` is `false` after each Destroy.],
)[
  #part("Why")[State holds generated passwords and keys. v0.8 moved it from plain text into
  an encrypted store keyed from the OS keychain; a bug here is a blocker by definition.]
  #part("Setup")[`network-starter` and real-test 01, which create only free resources
  (resource group, VNet, subnets, NSGs, a route table). A diagram deployed by v0.7 with
  Terraform for the upgrade checks: deploy it with the v0.7.0 build first, then upgrade.]
  #part("Session 0")[Plan, Deploy and Destroy of free resources: no charge, but real Azure,
  so it doubles as a dry run of the live routine before money is involved.]
]
