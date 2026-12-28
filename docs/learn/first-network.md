---
hide:
  - navigation
  - toc
lesson:
  number: 2
  track: design
  about: >-
    Start with nothing: a network, a subnet, a server and some storage, connected.
  card: Add boxes, nest them, connect them.
  picture: A hand-drawn network in Rubix, with a server in a subnet reading from a storage account
  read:
    Editing a diagram: editing.md
    Networking: networking.md
    Saving and opening: files.md
---

# Draw your first network

## The steps

1. On the start screen, click **Blank diagram**. (With a diagram already open: **File › New**.)
2. Press ++cmd+k++ or ++ctrl+k++ to open the toolbox. Click **Virtual network**. It appears with an address
   range already filled in.
3. Click **Subnet**, then **Virtual machine**. Each one goes inside the box that's selected, and becomes the
   selected box itself.
4. Click **Storage account**. Storage isn't part of a network, so it lands beside it.
5. Close the toolbox. Point at the edge of **vm-1**, and drag from it to the storage account. That says the
   server reads from it.
6. Double-click **vm-1** and give it a better name, such as `vm-web`.
7. Save with ++cmd+s++ or ++ctrl+s++.

The shield is yellow. That's Rubix noticing what a first drawing usually leaves out.

## Your turn

Click the shield and work through two of the warnings:

1. The server needs an identity of its own to read the storage. Click **Fix** on that one. Rubix then grants the
   access when you deploy, with no password anywhere.
2. Nothing filters the subnet's traffic. Open the subnet's settings, and under **Network security group** choose
   **New network security group**.

!!! tip "Changed your mind?"
    Every change is one step you can undo, with ++cmd+z++ or ++ctrl+z++.
