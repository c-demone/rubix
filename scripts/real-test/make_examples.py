#!/usr/bin/env python3
"""Writes the live-test diagrams in examples/real-test/ (run from the repo root).

Each file is small and cheap on purpose; see examples/real-test/README.md for
what each one proves, what it costs and how to run the session. The backend
test TestRealTestExamples checks they validate, compile and pass Review.
"""
import json
import os
import re

OUT = os.path.join(os.path.dirname(__file__), "..", "..", "examples", "real-test")
REGION = "canadacentral"
# Settings that go under "azure" (the app has the list, and a Go test keeps it right).
with open(os.path.join(os.path.dirname(__file__), "..", "..", "frontend", "src", "lib", "clouds.ts")) as f:
    AZURE = set(re.search(r"AZURE_KEYS = `(.*?)`", f.read(), re.S)[1].split())
KEY = "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"  # the deploying connection's key


class D:
    def __init__(self, fid, name, desc, env=None):
        self.fid, self.res, self.edges = fid, [], []
        self.meta = {"id": "real-test-" + fid, "name": name, "description": desc, "provider": "azure", "region": REGION,
                     "created_at": "2026-12-11T00:00:00Z", "updated_at": "2026-12-11T00:00:00Z"}
        if env:
            self.meta["environment"] = env

    def r(self, id, type, name, parent="", x=20, y=40, **props):
        res = {"id": id, "type": type, "name": name, "provider": "azure", "canvas": {"x": x, "y": y}, "region": REGION}
        if parent:
            group = any(x["id"] == parent and x["type"] == "management.resource_group" for x in self.res)
            res["resource_group" if group else "container_id"] = parent
        if props:
            res["properties"] = props
        self.res.append(res)
        return id

    def e(self, src, dst, rel):
        self.edges.append({"id": f"e{len(self.edges) + 1}", "source": src, "target": dst, "relationship": rel})

    def network(self, n, cidr="10.40", data_subnet=True, nat=False):
        """rg, VNet, an app subnet with an NSG (and NAT), optionally a data subnet."""
        self.r("rg", "management.resource_group", f"rg-rt-{n}", x=0, y=0)
        self.r("vnet", "network.vpc", f"vnet-rt-{n}", "rg", cidr_block=f"{cidr}.0.0/16")
        self.r("snet-app", "network.subnet", "snet-app", "vnet", cidr_block=f"{cidr}.1.0/24")
        self.r("nsg-app", "network.security_group", "nsg-app", "rg", x=0, y=0,
               description="App subnet: traffic inside the VNet only (Azure's default rules).")
        self.e("snet-app", "nsg-app", "protected_by")
        if data_subnet:
            self.r("snet-data", "network.subnet", "snet-data", "vnet", x=320, cidr_block=f"{cidr}.2.0/24")
            self.r("nsg-data", "network.security_group", "nsg-data", "rg", x=0, y=0,
                   description="Data subnet: traffic inside the VNet only.")
            self.e("snet-data", "nsg-data", "protected_by")
        if nat:
            self.r("nat", "network.nat_gateway", f"nat-rt-{n}", "rg", x=0, y=0,
                   description="Outbound for package and extension downloads: new VNets have no default outbound access.")
            self.e("snet-app", "nat", "egress_via")

    def vm(self, id="vm", name="vm-rt", parent="snet-app", **extra):
        return self.r(id, "compute.virtual_machine", name, parent, size="Standard_B1s", os="ubuntu-22.04", ssh_key=KEY, **extra)

    def write(self):
        for r in self.res:
            if "properties" in r:
                every = sorted(r["properties"].items())
                own = {k: v for k, v in every if k in AZURE}
                r["properties"] = {**({"azure": own} if own else {}), **{k: v for k, v in every if k not in AZURE}}
        d = {"version": "2.0.0", "metadata": self.meta, "resources": self.res, "edges": self.edges}
        with open(os.path.join(OUT, self.fid + ".rbx"), "w") as f:
            json.dump(d, f, indent=2)
            f.write("\n")


def main():
    # 01: network only, free. Also used for the production, change-window,
    # budget and retire checks.
    d = D("01-network-only", "rt-01-network", "Resource group, VNet, two subnets, NSGs and a route table. Free.")
    d.network("01")
    d.r("rt-app", "network.route_table", "rt-app", "rg", x=0, y=0,
        routes=[{"name": "on-prem-drop", "address_prefix": "192.168.0.0/16", "next_hop_type": "None"}])
    d.e("snet-app", "rt-app", "routed_by")
    d.write()

    # 02: one small Linux VM, no public IP, Entra sign-in on.
    d = D("02-one-vm-entra", "rt-02-vm-entra", "One B1s Linux VM, no public IP, Entra ID sign-in, NAT for outbound.")
    d.network("02", cidr="10.41", data_subnet=False, nat=True)
    d.vm(name="vm-rt-02", entra_login=True, identity_type="system_assigned")
    d.write()

    # 03: storage, private only, read by a VM through its identity; logs to a workspace.
    d = D("03-storage-private", "rt-03-storage", "Private-only storage account with a blob private endpoint, read by a VM's identity; logs to Log Analytics.")
    d.network("03", cidr="10.42", nat=True)
    d.vm(name="vm-rt-03", identity_type="system_assigned")
    d.r("st", "storage.object", "strt03data", "rg", x=0, y=0, storage_class="standard", account_replication="LRS", storage_network="private")
    d.r("pe", "network.private_endpoint", "pe-strt03-blob", "snet-data", x=0, y=0, pe_subresource="blob")
    d.r("zone", "network.private_dns_zone", "privatelink.blob.core.windows.net", "rg", x=0, y=0)
    d.r("log", "management.log_analytics", "log-rt-03", "rg", x=0, y=0, log_retention_days=30, log_daily_cap_gb=1)
    d.e("pe", "st", "private_link_to")
    d.e("pe", "zone", "registers_in")
    d.e("zone", "vnet", "linked_to")
    d.e("vm", "st", "reads_from")
    d.write()

    # 04: Bastion Developer (free) to reach a VM from the portal.
    d = D("04-bastion-dev", "rt-04-bastion-dev", "Bastion Developer (free) and a B1s VM with no public IP, reached from the Azure portal.")
    d.network("04", cidr="10.43", data_subnet=False, nat=True)
    d.vm(name="vm-rt-04")
    d.r("bas", "network.bastion", "bas-rt-04", "vnet", x=320, y=40, bastion_sku="developer")
    d.write()

    # 05: two small VNets peered, both halves.
    d = D("05-peering", "rt-05-peering", "Two small VNets peered (both halves). Free apart from data transfer.")
    d.r("rg", "management.resource_group", "rg-rt-05", x=0, y=0)
    d.r("hub", "network.vpc", "vnet-rt-05-hub", "rg", cidr_block="10.44.0.0/16")
    d.r("snet-hub", "network.subnet", "snet-hub", "hub", cidr_block="10.44.1.0/24")
    d.r("spoke", "network.vpc", "vnet-rt-05-spoke", "rg", x=420, cidr_block="10.45.0.0/16")
    d.r("snet-spoke", "network.subnet", "snet-spoke", "spoke", cidr_block="10.45.1.0/24")
    d.r("nsg", "network.security_group", "nsg-rt-05", "rg", x=0, y=0, description="Inside the VNets only.")
    d.e("snet-hub", "nsg", "protected_by")
    d.e("snet-spoke", "nsg", "protected_by")
    d.e("hub", "spoke", "peered_with")
    d.write()

    # 06: Key Vault, RBAC-only, private only, audit logs to a workspace.
    d = D("06-key-vault", "rt-06-key-vault", "RBAC-only Key Vault, private only, with a vault private endpoint; audit logs to Log Analytics.")
    d.network("06", cidr="10.46")
    d.r("kv", "security.key_vault", "kv-rt-06-demo", "rg", x=0, y=0, kv_network="private")
    d.r("pe", "network.private_endpoint", "pe-kv-rt-06", "snet-data", x=0, y=0, pe_subresource="vault")
    d.r("zone", "network.private_dns_zone", "privatelink.vaultcore.azure.net", "rg", x=0, y=0)
    d.r("log", "management.log_analytics", "log-rt-06", "rg", x=0, y=0, log_retention_days=30, log_daily_cap_gb=1)
    d.e("pe", "kv", "private_link_to")
    d.e("pe", "zone", "registers_in")
    d.e("zone", "vnet", "linked_to")
    d.write()

    # 07: targets: pinned, then deliberately wrong.
    d = D("07-targets", "rt-07-targets", "Resource group and VNet only: choose your subscription, then edit it to a wrong one to prove runs refuse.")
    d.network("07", cidr="10.47", data_subnet=False)
    d.write()

    # 08: the same network, for a second subscription with the same connection.
    d = D("08-second-subscription", "rt-08-second-sub", "The 01 network for a second subscription, deployed with the same connection.")
    d.network("08", cidr="10.48")
    d.write()

    # 09: terminal through Bastion: Bastion Standard with Native client.
    d = D("09-bastion-terminal", "rt-09-terminal", "Bastion Standard with Native client and a B1s VM: Open terminal from Rubix. About USD 0.36/h; destroy within the hour.")
    d.network("09", cidr="10.49", data_subnet=False, nat=True)
    d.vm(name="vm-rt-09")
    d.r("bsnet", "network.subnet", "AzureBastionSubnet", "vnet", x=320, y=40, cidr_block="10.49.255.0/26")
    d.r("bas", "network.bastion", "bas-rt-09", "bsnet", bastion_sku="standard", bastion_tunneling=True)
    # The app subnet's NSG lets Bastion in on SSH.
    for r in d.res:
        if r["id"] == "nsg-app":
            r["properties"]["description"] = "SSH from Azure Bastion only."
            r["properties"]["ingress"] = [{"name": "ssh-from-bastion", "protocol": "tcp", "from_port": 22, "to_port": 22,
                                           "cidr": "10.49.255.0/26", "action": "allow", "description": "AzureBastionSubnet"}]
    d.write()


if __name__ == "__main__":
    os.makedirs(OUT, exist_ok=True)
    main()
