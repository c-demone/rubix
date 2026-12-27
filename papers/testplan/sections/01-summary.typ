// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *
#import "counts.gen.typ": check-total, check-counts

#section("flask", [Summary])

#lead[Rubix gets one full test pass before v1.0, as you decided on 18 December: no hands-on
testing until the features are in, then everything at once, with what it finds shipped as
v0.9.x patches. This plan is that pass. Most of it runs free in demo mode; the live part is six
short sessions on your own subscription, about CA\$12 in all.]

#stats(
  ([17], [tests, each with a question, a setup and a rule for passing]),
  ([#check-total], [boxes to tick, every one from the v0.7 and v0.8 lists kept]),
  ([CA\$0], [for everything in CI, at your desk and in read-only Plans]),
  ([≈ CA\$12], [for all six live sessions, under a CA\$30 budget alert]),
)

== What the plan answers

Rubix already tests itself well where a computer can judge the answer: Go unit tests and
golden files, `terraform validate`, template plans against a mocked provider, tflint and
Checkov, and a smoke test that opens the real app. What no CI job can say is whether the app
feels right in a person's hands, and whether Azure does what the Plan promised. That needs a
person, a Mac and a subscription, and it needs a written order so nothing is skipped.

#table(
  columns: (auto, 1.7fr, auto, auto),
  [ID], [The question], [Tier], [Checks],
  [R1], [Does master build and pass on your Mac, and do the price names still match Azure's list?], [Desk], [#check-counts.at("R1")],
  [R2], [Does drawing on the canvas behave, including the v0.9 tabbed panel and badges?], [Desk], [#check-counts.at("R2")],
  [R3], [Do identities, grants, roles and Entra sign-in come out right?], [Desk], [#check-counts.at("R3")],
  [R4], [Do Bastion, private endpoints and Check connectivity tell the truth about the network?], [Desk], [#check-counts.at("R4")],
  [R5], [Do Review, rule packs, tags, budgets and pick lists catch what they should?], [Desk], [#check-counts.at("R5")],
  [R6], [Do targets, production, versions, Promote and the Deployments page hold up?], [Desk], [#check-counts.at("R6")],
  [R7], [Do OpenTofu, the lock files and encrypted state work on a real deploy?], [Live, free], [#check-counts.at("R7")],
  [R8], [Do the Assistant, the agents and the design doc work with real models?], [Desk], [#check-counts.at("R8")],
  [R9], [Does Rubix install and update itself on macOS, Windows and Linux?], [Desk], [#check-counts.at("R9")],
  [R10], [Does every Plan succeed against your subscription, and do wrong targets stop?], [Read-only], [#check-counts.at("R10")],
  [R11], [Do real-test 01 to 08 deploy, lock, change and destroy as promised?], [Live], [#check-counts.at("R11")],
  [R12], [Does Open terminal reach a VM with no public IP?], [Live], [#check-counts.at("R12")],
  [R13], [Do shared state and the Rubix Deployer role keep secrets where they belong?], [Live], [#check-counts.at("R13")],
  [R14], [Do the web app template, your own images and scale-set sign-in work live?], [Live], [#check-counts.at("R14")],
  [R15], [Does the secure HPC landing zone route and block as drawn?], [Live, \$1/h+], [#check-counts.at("R15")],
  [R16], [Does the CycleCloud template run a small Slurm cluster?], [Live, \$1/h+], [#check-counts.at("R16")],
  [R17], [Is Rubix clear, forgiving and readable for someone new? Runs straight after R2.], [Desk], [#check-counts.at("R17")],
)

== Where it sits in the road to v1.0

#cards(columns: 2,
  ("check", [Done: v0.8.0], [Tagged 19 December 2026 with every v1.0 feature in: OpenTofu, encrypted and shared state, rule packs, tags, export, Check connectivity, the MCP server, three new templates, the Assistant, the design doc and in-app updates.]),
  ("layers", [Next: the v0.9 UI review], [The tabbed right-side panel, badges that fit their box, the top bar at 1440 px, the dock, the thinking mark, and chat history with a keep-for-N-days setting. The pass checks the polished UI, so these come first.]),
  ("flask", [Then: this test pass], [Sections 5 and 6, in order. Every problem goes in the issue log (appendix C) and becomes a small v0.9.x patch; its test runs again after the fix.]),
  ("flag", [Then: docs review, triage, v1.0.0], [The docs read-through, the automated issue triage you planned, then the tag. Code signing waits until after v1.0, as you decided on 19 December.]),
)

#callout(kind: "idea", title: [Azure is the referee])[
  A test passes when Azure agrees with Rubix, not when Rubix agrees with itself. After a
  Deploy, `az resource list` must show exactly the diagram; after Check connectivity, a real
  `nc` from the VM must give the same answer; the next day, Cost Management must show what the
  cost pill predicted. Section 4 sets these baselines out.
]
