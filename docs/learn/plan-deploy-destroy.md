---
hide:
  - navigation
  - toc
lesson:
  number: 5
  track: run
  about: >-
    Read a plan, deploy it and clean up, first as a simulation and then for real.
  card: Read the plan, deploy it, clean up.
  picture: The deploy dock in Rubix after a finished plan, listing what would be created
  read:
    Connections: connections.md
    Deployments: deployments.md
    Where state lives: state.md
---

# Plan, deploy, destroy

## The steps

1. Open the **Web tier** template. Click **Choose where this deploys** in the top bar, pick a **Demo** subscription, and click **Save**.
2. Click **Plan**. The dock checks the diagram and the sign-in, writes the OpenTofu files, and works out the
   changes. Read the line at the top: how many to create, change and destroy.
3. Open the dock's **Plan diff** tab for the details. A plan never changes anything.
4. Click **Deploy**. Each box lights up as it's created. The simulation takes about half a minute.
5. Click **Destroy**. Rubix lists what would be deleted, with anything that holds data at the top. It goes ahead
   only when you type the diagram's name.

## Your turn: for real

This needs an Azure subscription. **Network starter** has nothing in it that Azure charges for by the hour.

1. Open **Connections** on the left, choose **Add connection**, and [sign in with Azure](../connections.md).
2. Open the **Network starter** template and pick your subscription in the top bar.
3. **Plan**, read it, then **Deploy**.
4. Look at the result in the Azure portal, then **Destroy** it from Rubix.
