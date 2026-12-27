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
The diagram *is* the infrastructure: Rubix compiles it to Terraform, shows the plan, and
deploys it to your own subscription, so the drawing and what's running never drift apart.

[Download Rubix](download.md){ .md-button .md-button--primary } [Quickstart](quickstart.md){ .md-button }

![The Rubix design canvas with the HPC cluster template, light theme](assets/screenshots/canvas-hpc-light.png)

<div class="grid cards" markdown>

-   **Design**

    Start from a template or a blank canvas. Add resources from the toolbox, nest them in
    resource groups, VNets and subnets, and connect them. Every field is checked as you type.

-   **Review the cost**

    See an estimated monthly cost for the diagram, in CAD or USD, before anything is created.

-   **Deploy safely**

    Plan first (read-only, free), then Deploy and Destroy from the deploy dock. Credentials
    stay in your OS keychain and every run checks it's signed in to the right tenant and
    subscription.

-   **Try it without a subscription**

    Demo mode simulates sign-in and deploys, so you can explore everything without an Azure
    account.

</div>

## Where to start

- [Download Rubix](download.md) and [install it](install.md)
- [Quickstart: plan your first diagram](quickstart.md)
- [Connect your Azure subscription](connections.md)
- [How Rubix works](architecture.md) and its [design system](design-system.md)

Rubix targets Azure today, with AWS and GCP behind the same interfaces later. It is open
source: [github.com/c-demone/rubix](https://github.com/c-demone/rubix).
