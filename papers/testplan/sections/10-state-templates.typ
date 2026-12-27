// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

== State, templates and the big sessions

The last four tests deploy whole templates. R13 and R14 cost cents. R15 and R16 are
the only sessions above a dollar an hour: each runs alone, on an evening with nothing else
planned, with a timer.

#rtest("R13", [Shared state and the deployer role], tiers: ("live",), session: "C", cost: "≈ CA$0.50",
  question: [Does state kept in Azure stay encrypted and locked, do the state checks catch a weak account, and does the Rubix Deployer role keep storage keys out of state?],
  pass: [Every R13 box ticked; the state blob is ciphertext only; a second machine is refused while the lock is held; with the deployer role, no `primary_access_key` appears in the decrypted state.],
)[
  #part("Why")[Shared state is how Rubix will be used by a team. Getting the lock or the key
  wrapping wrong means two people overwriting each other's state, or secrets readable by
  anyone with blob access.]
  #part("Setup")[The *State storage (personal)* and *(enterprise)* templates; the Mac and the
  Linux machine (the two machines for the lock); a test service principal with a secret, a
  certificate and an OIDC credential, deleted after the session.]
  #callout(kind: "warn", title: [Names you can't reuse for a while])[
    The state templates turn on Key Vault purge protection and storage soft delete. After
    Destroy, the vault name stays reserved until its retention period ends, so add a suffix
    (`-t1`, `-t2`) to vault names if you need to run R13 twice.
  ]
]

#rtest("R14", [Web app, images and scale-set sign-in], tiers: ("live",), session: "D", cost: "≈ CA$0.80",
  question: [Does the small-business web app serve HTTPS from two zones and survive a server stopping, can VMs boot your own and Marketplace images, and does Entra sign-in work on a scale set?],
  pass: [Every R14 box ticked; the site answers on 443 only; preflight stops a Deploy whose image isn't in the region; `az ssh vm` signs in to a scale-set instance.],
)[
  #part("Why")[The web app template is the one a small business would deploy first. Images
  and scale sets are what the HPC templates build on.]
  #part("Setup")[The template as shipped; a Compute Gallery with one image version (made from
  a B1s VM, then the VM deleted); a Marketplace image whose plan has no software charge; a
  1-instance B1s scale set.]
  #callout(kind: "warn", title: [Marketplace terms are yours to accept])[
    Turning on *accept its terms* makes Rubix accept the publisher's terms in your name. Read
    them on the offer's page first, and choose an image whose software price is zero.
  ]
]

#rtest("R15", [Secure HPC landing zone], tiers: ("dear",), session: "E", cost: "≈ CA$6.60",
  question: [Does the hub-and-spoke template route the spoke's traffic through Azure Firewall, allow only the listed domains, and keep storage and Key Vault private?],
  pass: [Every R15 box ticked; `curl https://archive.ubuntu.com` works and `curl http://example.com` is blocked from the login node; both resource groups are gone within 90 minutes.],
)[
  #part("Why")[It's the template that matters most at work, and the firewall's rules are the
  part no mocked provider can check.]
  #part("Setup")[The template as shipped. Azure Firewall Standard is about US\$1.25 an hour
  and dominates the cost. Deploy, check, destroy; nothing else that evening.]
]

#rtest("R16", [Azure CycleCloud], tiers: ("dear",), session: "F", cost: "≈ CA$2.75",
  question: [Does the CycleCloud template give a working CycleCloud server that can run a small Slurm cluster with nothing public, using only the roles Rubix grants?],
  pass: [Every R16 box ticked; a test job runs on a cluster node; Destroy removes everything Rubix made, and any leftover node VMs are noted.],
)[
  #part("Why")[Your day job is CycleCloud and Slurm on Azure. This is the template you'd show
  colleagues, so it has to work end to end, including the reduced role.]
  #part("Setup")[The template as shipped (a `D4s_v5` server and Bastion Standard); a cluster
  of one scheduler and two execute nodes, the nodes `D2s_v5` as Spot. Accepting the
  CycleCloud image's Marketplace terms is yours to do, as in R14.]
]
