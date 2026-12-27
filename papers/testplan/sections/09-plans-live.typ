// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

== Read-only Plans

Now Rubix meets your subscription, but only to read: R10 signs in and plans without creating anything.

#rtest("R10", [Read-only Plans on your subscription], tiers: ("read",), cost: "free",
  question: [Does every template and test diagram plan cleanly against a real subscription, and does a wrong or unreachable target stop before anything runs?],
  pass: [Every R10 box ticked; a Plan never creates, changes or deletes anything (the subscription's activity log shows only reads).],
)[
  #part("Why")[A Plan against Azure is the cheapest way to find what the mocked provider in
  CI can't: a size your subscription can't use, a role your identity lacks, a provider not
  registered.]
  #part("Setup")[The browser sign-in connection; the second subscription if you have one; the
  nine templates and the HPC cluster template. Plan only; never press Deploy in R10.]
]

#section("cloud", [Live sessions])

#lead[Six tests deploy for real, in six short sessions, cheapest first: the `examples/real-test/` kit in R11 and R12, then whole templates. Each session destroys everything it made the same day.]

== The core loop and the terminal

#rtest("R11", [The live core loop], tiers: ("live",), session: "A", cost: "≈ CA$0.60",
  question: [Do real-test 01 to 08 deploy, show up correctly in the portal, survive the production checks (locks, change windows, rollback, Promote, retire) and destroy cleanly?],
  pass: [Every R11 box ticked; `az resource list` matches each diagram; `az group exists` is `false` after each Destroy; the next day Cost Management shows cents, within the R11 baseline.],
)[
  #part("Why")[This is the loop Rubix exists for: draw, see the cost, deploy, change safely,
  destroy. The production checks on 01 are the ones that protect real systems at work.]
  #part("Setup")[One afternoon, one file at a time, each destroyed before the next is
  deployed. 01, 05, 07 and 08 create only free resources; 02, 03 and 04 cost about US\$0.06 an
  hour each (a B1s VM and a NAT gateway); 06 about US\$0.01 an hour.]
  #part("Session A")[About four hours of wall-clock time, about two hours of paid resources
  in total. Section 7 has the arithmetic.]
]

#rtest("R12", [Terminal through Bastion], tiers: ("live",), session: "B", cost: "≈ CA$0.60",
  question: [Does right-click › Open terminal give a working shell on a VM with no public IP, through the diagram's own Bastion?],
  pass: [Every R12 box ticked; a shell opens and runs commands; the same VM is reachable with `az network bastion ssh`; everything is destroyed within the hour.],
)[
  #part("Why")[Bastion Standard costs about US\$0.29 an hour while it exists, whether anyone
  uses it or not. That's why 09 is a session of its own.]
  #part("Setup")[`09-bastion-terminal.rbx`; the Azure CLI on the Mac; your private key in
  `ssh-agent` (`ssh-add`) or unencrypted in `~/.ssh`. Set a phone timer for 50 minutes when
  Deploy starts.]
]
