# Quickstart

This walks through a first diagram in about ten minutes: explore with demo mode, then
plan for real against your own subscription. Planning is read-only and costs nothing.

## 1. Pick a template

When Rubix opens, pick a template to see what is in it, then **Use this template**:

![The start screen: the templates in a list, and the picked one as a toy model with its price and what you fill in](assets/screenshots/template-picker.png)
*The start screen: each template as a toy model, with its size and a rough monthly cost.*

| Template | What it is |
|---|---|
| **Network starter** | A resource group, a virtual network and a subnet. Free to deploy: the safest first real run. |
| **Small-business web app** | Two web servers in two zones behind a load balancer (443 only), private Key Vault and storage, logs and a budget. See [Templates](templates.md#small-business-web-app). |
| **Web tier** | A load balancer in front of two web servers, with a storage account for assets. |
| **HPC cluster (Slurm)** | Login node, Slurm controller and four compute nodes on a private network, with shared storage. |
| **Secure HPC landing zone** | Hub and spoke: firewall allow-list, Bastion only, private storage and Key Vault, no public IPs. See [Templates](templates.md#secure-hpc-landing-zone). |
| **Azure CycleCloud** | The CycleCloud server (Marketplace image), its identity and role, a private locker and subnets for its clusters. See [Azure CycleCloud](cyclecloud.md). |
| **Rubix deployer role** | The custom role to deploy with, so storage keys stay out of state. Deploy once per subscription as an Owner; see [Where state lives](state.md#keeping-secrets-out-of-state). |
| **State storage (personal)** / **(enterprise)** | Storage and Key Vault keys for [shared state](state.md#shared-state-in-azure-storage): one account and key, or per team for a platform team ([guide](platform-state.md)). |

The template opens on the **Design** canvas. Double-click any box to see and change its settings
in the inspector on the right.

## 2. Try a simulated deploy

First, restart in **demo mode**: click **or try a demo** in the top bar, or use **Settings › General › Demo
mode**. Sign-in and deploys are simulated until you close Rubix.

Open the template again, click the target at the top, pick a demo subscription, **Save**, then click **Plan**, then
**Deploy**. The deploy dock at the bottom shows each step with live progress, and each
box lights up as it's created. Nothing is created: demo mode replays a scripted run.
**Leave demo mode** is in the same place in Settings.

![The deploy dock after a finished simulated deploy: steps on the left, the log on the right](assets/screenshots/deploy-dock.png)
*The deploy dock: each step on the left, the log on the right.*

## 3. Change something

- Open the toolbox with **+** (or ++cmd+k++ / ++ctrl+k++) and drag a **Virtual machine**
  into a subnet.
- Drag from the edge of the new VM to the storage account to let it read from it. Rubix grants the
  access when you deploy.
- Open the subnet (double-click its title) and pick a **Network security group** to protect it.
- Right-click a box for **Duplicate**, **Move to** and **Delete**.

Problems show up under the field as you type. ++cmd+z++ / ++ctrl+z++ undoes anything. See
[Editing a diagram](editing.md) for the details. Save with ++cmd+s++ / ++ctrl+s++: see
[Saving and opening](files.md).

## 4. Connect your subscription

Open **Connections** in the left rail, then **Add connection**:

1. Choose **Sign in with Azure** (recommended: nothing secret is stored).
2. Enter a name, your **tenant ID** and your **subscription ID**. `az account show` prints
   both.
3. Click **Add and sign in** and finish signing in in your browser.
4. Open **SSH key** on the connection card and check it shows your public key. Rubix fills
   it from `~/.ssh` when it can.

The card shows **Signed in** and the account it acts as. Details in
[Connections](connections.md).

## 5. Plan for real

Pick your connection in the top bar, open **Network starter**, and click **Plan**. Rubix
turns the diagram into Terraform code and runs a plan with OpenTofu against your subscription.
The dock lists what would be created. Nothing is created until you click **Deploy**.

!!! tip "Your first real deploy"
    **Network starter** has no hourly-charged resources (a resource group, a virtual
    network and a subnet), which makes it a safe first **Deploy** and **Destroy**. Templates with VMs cost
    money while they run, shown as the estimate in the top bar. The day after a deploy, the
    [Costs page](costs.md#actual-costs) shows what Azure billed.

## 6. Destroy

**Destroy** never removes anything straight away. It first works out what it would
remove (a destroy plan, read-only) and lists it, with anything that holds data
(storage accounts, disks, file shares, Lustre, key vaults) at the top in red. Each
diagram box is listed once, with its parts counted. To go ahead, type the diagram's name:
pasting it is blocked, so it's a deliberate step, and it's different for every diagram.

Rubix then plans the destroy again and checks it matches what you reviewed. If anything
changed in between (someone deployed more, or removed something), it stops without
destroying anything and asks you to review the new list.

Production diagrams can't be destroyed at all: see
[Production and live systems](production.md).
