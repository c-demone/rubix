---
hide:
  - navigation
---

<div class="rx-hero" markdown>
![Rubix](assets/images/rubix-mark.png){ .rx-hero__logo }

# Rubix
</div>

**Draw your architecture. See what it costs. Deploy it.**

Rubix is a desktop app for designing cloud infrastructure visually and deploying it.
The diagram *is* the infrastructure: Rubix compiles it to Terraform code, shows the plan, and
deploys it with OpenTofu to your own subscription, so the drawing and the
deployment come from the same file.

[Download Rubix](download.md){ .md-button .md-button--primary } [Learn Rubix](learn/index.md){ .md-button }

![The Rubix design canvas with the HPC cluster template, light theme](assets/screenshots/canvas-hpc-light.png)

<div class="grid cards" markdown>

-   **Design**

    Start from a template or a blank canvas. Add resources from the toolbox, nest them in
    resource groups, VNets and subnets, and connect them. Every field is checked as you type.

-   **Check it**

    [Review](review.md) finds security and reliability problems as you draw, and says exactly what
    the internet can reach and why. Many come with a one-click fix.

-   **Know the cost**

    See the [monthly estimate](costs.md) before anything is created, set a budget, and compare it
    with what Azure bills once it's deployed.

-   **Deploy safely**

    Plan first (read-only, free), then Deploy and Destroy from the deploy dock. Credentials
    stay in your OS keychain and every run checks it's signed in to the right tenant and
    subscription.

-   **Ask the Assistant**

    Describe what you need and get a checked design to accept or reject, or have a finding
    explained. [Bring your own model](assistant.md), or a local one.

-   **Try it without a subscription**

    Demo mode simulates sign-in and deploys, so you can explore everything without an Azure
    account.

</div>

## Where to start

- [Download Rubix](download.md) and [install it](install.md)
- [Quickstart: plan your first diagram](quickstart.md)
- [Learn Rubix: eight short lessons](learn/index.md)
- [Connect your Azure subscription](connections.md)
- [Put your company's rules on the drawing](guardrails.md)
- [How Rubix works](architecture.md) and its [design system](design-system.md)

Rubix deploys to Azure today. [Where Rubix is going](roadmap.md) says what comes next. It is open
source: [github.com/c-demone/rubix](https://github.com/c-demone/rubix).
