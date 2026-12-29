# Where Rubix is going

**Draw your architecture once. Rubix checks it against your company's rules, then deploys it: on Azure today, AWS
next, and Google Cloud later.**

This page says what we're building and in what order. It has no dates, because each release ships when it's ready.

## The idea that makes it possible

![One design, a compiler for each cloud](assets/diagrams/clouds-light.svg#only-light)
![One design, a compiler for each cloud](assets/diagrams/clouds-dark.svg#only-dark)

Your diagram isn't a picture of Terraform code. Rubix keeps its own description of the design (in the code it's called
the IR, for *intermediate representation*), and a **compiler** turns that into code for one cloud. Review, the network
checks and the cost estimate all read the description, not the code. A new cloud needs its own compiler, prices, rules
and network behaviour. The canvas and the way you work stay the same.

## Now: Azure, done properly

- Draw, check, price, deploy and look after Azure architectures
- [Your company's rules](guardrails.md) checked as you draw
- Joining a [hub someone else owns](hub.md), with the request for its owner written for you
- An [Assistant](assistant.md) that proposes and never deploys

**On the way to version 1.0:** a full round of testing on real Azure, finishing touches to the design, and the
[lessons](learn/index.md) as films. The [diagram file](files.md#shared-settings-and-azures-own) already keeps what every
cloud shares apart from what is Azure's own, so files you save now are ready for a second cloud.

## Next: more of Azure

- Kubernetes (AKS), databases, web application firewalls and VPN gateways
- Rules shared from a git repository
- Finding what changed in Azure behind the diagram's back, and drawing what you already have

## Then: AWS

The same canvas and the same kind of rules, with AWS's own services, prices and network behaviour.

**What about turning an Azure design into an AWS one?** Rubix will draft it, show what it changed, and list what you have
to decide. It won't be one click, and we'd be wary of any tool that says it is:

| | From Azure to AWS |
|---|---|
| **Carries over** | Networks, subnets, servers, disks, storage, load balancers, and how they connect |
| **Needs a choice** | Server sizes, regions, disk types |
| **Works differently** | Security groups (in AWS they can't deny), subnets (in AWS each sits in one zone), hubs |
| **Needs a new design** | Resource groups, sign-in and roles |

## Later: Google Cloud

The same again, once AWS has shown what the shared part should be.

## What won't change

- **The diagram is the source.** What you draw is what gets deployed.
- **The code is yours.** It's ordinary OpenTofu and Terraform code, and you can leave with it.
- **Nothing is deployed without you.** Not by the Assistant, and not by an agent.
- **It runs on your computer,** with your own sign-in.

Something missing, or in the wrong order? [Tell us](https://github.com/c-demone/rubix/issues).
