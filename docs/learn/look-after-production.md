---
hide:
  - navigation
  - toc
lesson:
  number: 7
  track: run
  about: >-
    Mark a diagram as production, see what that protects, and go back to an earlier version.
  card: Protection, and going back a version.
  picture: The Versions tab in Rubix, listing two deployed versions of a production diagram
  read:
    Production and live systems: production.md
    Change windows: production.md#changing-production-the-change-window
    Promote from a dev copy: production.md#promote-rehearse-in-dev-then-promote
---

# Look after production

## The steps

1. Open the **Web tier** template. Click **Choose where this deploys** in the top bar, pick a **Demo** subscription, and click **Save**.
2. Click **Development** beside the diagram's name and choose **Production**. The top bar turns red and
   **Destroy** is off. In Azure, the resource groups will be locked against deleting.
3. Click the shield. There's a new warning: the diagram's state is only on this computer. For a real system,
   [keep it in Azure Storage](../state.md#shared-state-in-azure-storage).
4. Click **Deploy** and let it finish.
5. Add another **Storage account** from the toolbox, and **Deploy** again.
6. Open the dock's **Versions** tab. Each deploy kept the design it used. Click **Roll back to this** on
   **v1**. The canvas goes back to it, as one edit you can undo. **Deploy** would put it in place.

## When a change deletes something

On a real production system, a Deploy that would delete or replace anything stops first and opens a
**change window**. You see what goes, agree to each thing that holds data, and type the diagram's name. Demo mode
doesn't show this, because it has no real resources to compare with.

## Your turn

Choose **File › Make Dev Copy…** and look at the top bar. The copy isn't production, so you can try things in
it, and **Promote…** brings the changes back.
