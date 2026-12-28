---
hide:
  - navigation
  - toc
lesson:
  number: 1
  track: start
  about: >-
    Find your way around: the start screen, the canvas, the side panel and the dock.
  card: The canvas, the side panel and the dock.
  picture: The HPC cluster template open in Rubix, with a virtual machine selected and its settings on the right
  read:
    Quickstart: quickstart.md
    Editing a diagram: editing.md
---

# Meet Rubix

## The steps

1. Open Rubix. On the start screen, click **HPC cluster (Slurm)** to see it as a toy model, then **Use
   this template**.
2. This is the **canvas**. Scroll to move around it. Pinch, or hold ++cmd++ or ++ctrl++ and scroll, to zoom.
3. Boxes sit inside other boxes, as they do in Azure: machines in a subnet, subnets in a network.
   Double-click **vm-login** to open its settings in the **side panel**.
4. Click the **shield** in the top bar. **Review** opens in the same panel, as a second tab: what Rubix
   thinks of the design.
5. Click the **amount** beside it for the monthly estimate, one line for each resource.
6. Click **Choose where this deploys** in the top bar, pick a **Demo** subscription, and click **Save**.
7. Click **Plan**. The **dock** opens at the bottom with each step. Nothing is created: it's a simulated run.

## Your turn

Without leaving this template, find:

- the size of **vm-login**
- which network security group protects it
- which part of the design costs the most

??? success "Where to look"

    The size is in the side panel. The security group is a small badge on the subnet, and in the subnet's
    settings. The estimate lists the most expensive resource first.
