# Azure CycleCloud

The **Azure CycleCloud** template builds the environment CycleCloud runs in. CycleCloud then
creates and removes its clusters' VMs and scale sets itself, so the nodes aren't in the diagram.
Rubix owns the network, the server, its identity and its storage, and CycleCloud owns the
clusters.

![Azure CycleCloud environment](assets/diagrams/cyclecloud-light.svg#only-light)
![Azure CycleCloud environment](assets/diagrams/cyclecloud-dark.svg#only-dark)

## What's in it

| Part | Details |
|---|---|
| **CycleCloud server** | `vm-cyclecloud`, D4s_v5 with a 128 GB OS disk, from Microsoft's Marketplace image `azurecyclecloud:azure-cyclecloud:cyclecloud8-gen2:latest` with its purchase plan. No public IP. |
| **Identity** | `id-cyclecloud`, a user-assigned managed identity the server runs as, with Microsoft's **CycleCloud Orchestrator** custom role on `rg-cyclecloud` (see below). |
| **Locker** | `stcyclecloudlocker`, private only (private endpoint, DNS zone linked). `id-cyclecloud-locker` has **Storage Blob Data Reader** on it for the cluster nodes. |
| **Network** | `snet-cyclecloud` for the server; `snet-compute` (a /22, about 1,000 addresses) for the nodes CycleCloud creates; `AzureBastionSubnet`; `snet-endpoints`. Each subnet has an NSG. Both workload subnets reach out through **NAT gateway** `nat-cyclecloud`. |
| **Access** | **Azure Bastion** Standard with native client on. The server's NSG allows 443 and 22 from the Bastion subnet only. |
| **Logs** | Log Analytics, for every resource that has logs. |

It costs about USD 430 a month before any clusters run, mostly the server VM and Bastion.

The connectivity tests pin two facts: nothing reaches the server from the internet, and the
server reaches out through the NAT gateway.

## The Orchestrator role

The role is
[Microsoft's documented CycleCloud Orchestrator role](https://learn.microsoft.com/azure/cyclecloud/how-to/managed-identities),
granted on the resource group rather than the subscription, with two changes:

- **No resource group create or delete.** Clusters go into `rg-cyclecloud`, so CycleCloud
  doesn't need to make its own groups.
- **No role assignment rights** (`Microsoft.Authorization/roleAssignments/*` and
  `roleDefinitions/*`). CycleCloud needs these only to put managed identities on the cluster VMs
  it creates. If you use that feature, add both lines back to the role's **Actions**. Review will
  then warn that the role can change who has access, which is true, and the warning is the
  reminder.

## Deploy it

1. Set your SSH public key on the connection.
2. Change `stcyclecloudlocker` to a name that's unique across Azure.
3. **Marketplace terms.** `vm-cyclecloud` has **Accept the image's terms** on, which is needed
   the first time anyone in the subscription deploys CycleCloud. If someone already accepted
   them, preflight says so: turn the setting off (Inspector › Advanced).
4. Plan, then Deploy. Deploying a custom role and its role assignment needs Owner, User Access
   Administrator or the [Rubix deployer role](state.md#keeping-secrets-out-of-state).

## First sign-in

1. Open the web UI through Bastion. From a terminal with the Azure CLI:

    ```sh
    az network bastion tunnel --name bas-cyclecloud --resource-group rg-cyclecloud \
      --target-resource-id $(az vm show -g rg-cyclecloud -n vm-cyclecloud --query id -o tsv) \
      --resource-port 443 --port 8443
    ```

    Then browse to `https://localhost:8443` and create the admin account.

2. In **Add Subscription**, CycleCloud finds the managed identity. Pick `rg-cyclecloud` as the
   resource group for clusters.
3. Under **Storage Locker Configuration**, choose `stcyclecloudlocker` and, as the
   **Locker Identity**, `id-cyclecloud-locker`.
4. When you create a cluster, put its nodes in **snet-compute**.

For a shell on the server, use [Terminal through Bastion](terminal.md) in Rubix, or
`az network bastion ssh`.

## Why the locker still accepts keys

Rubix turns storage access keys off by default. Here they stay on, and Review notes it
(`storage.shared-key-on`), because the CycleCloud server gives nodes SAS tokens for the locker.
That only works with keys. The account is still private: nothing outside the virtual network
can reach it.

## Growing it

- **Scratch storage.** Drag in **Azure Managed Lustre** with its own subnet (a /24 or larger)
  and mount it from your cluster templates. Review checks the Lustre ports and subnet size.
- **Your organisation's hub.** Peer `vnet-cyclecloud` with the hub (see
  [Connecting to your organisation's hub](hub.md)). Then replace the NAT gateway with a route to
  the hub firewall, and allow the domains CycleCloud needs there.
- **Your own node images.** Build them in a Compute Gallery and use their resource IDs in
  CycleCloud's cluster templates. Rubix's [image fields](editing.md#your-own-images) are for
  VMs that Rubix itself deploys.
