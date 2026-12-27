// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R10", [Read-only Plans on your subscription],
  materials: [The browser sign-in connection; the second subscription if you have one; the nine templates and the HPC cluster template. Plan only. About an hour.],
  lab([Plan the HPC cluster template, a VNet with a Basic Bastion and a Review-fixed NSG, and a diagram with managed identities, a custom role and an Entra sign-in VM.],
    see: [Each Plan succeeds.]),
  lab([Plan each of the nine templates once.],
    record: [Pass or the first error for each.]),
  lab([Two diagrams, one connection, two subscriptions: Plan both. Then edit one `.rbx` to a subscription you can't reach and Plan.],
    see: [Each signs in to its own; the unreachable one stops at sign-in with a clear message.]),
  lab([Plan a production diagram. Open the VM size picker with the connection set.],
    see: [Locks and `prevent_destroy` plan cleanly; sizes your subscription can't use are greyed.]),
  lab([Check that nothing was created.],
    cmd: ```sh
az monitor activity-log list --offset 2h --query "[?operationName.value!=null].operationName.value" -o tsv | sort -u
```,
    see: [Read and list operations only; no write or delete.]),
)
