{
  "version": "2.0.0",
  "metadata": {
    "id": "real-test-02-one-vm-entra",
    "name": "rt-02-vm-entra",
    "description": "One B1s Linux VM, no public IP, Entra ID sign-in, NAT for outbound.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-11T00:00:00Z",
    "updated_at": "2026-12-11T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-rt-02",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral"
    },
    {
      "id": "vnet",
      "type": "network.vpc",
      "name": "vnet-rt-02",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0,
        "width": 348,
        "height": 244
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "cidr_block": "10.41.0.0/16"
      }
    },
    {
      "id": "snet-app",
      "type": "network.subnet",
      "name": "snet-app",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56,
        "width": 300,
        "height": 164
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "cidr_block": "10.41.1.0/24"
      }
    },
    {
      "id": "nsg-app",
      "type": "network.security_group",
      "name": "nsg-app",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "App subnet: traffic inside the VNet only (Azure's default rules)."
      }
    },
    {
      "id": "nat",
      "type": "network.nat_gateway",
      "name": "nat-rt-02",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 268
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Outbound for package and extension downloads: new VNets have no default outbound access."
      }
    },
    {
      "id": "vm",
      "type": "compute.virtual_machine",
      "name": "vm-rt-02",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56
      },
      "region": "canadacentral",
      "container_id": "snet-app",
      "properties": {
        "azure": {
          "entra_login": true,
          "identity_type": "system_assigned",
          "size": "Standard_B1s"
        },
        "os": "ubuntu-22.04",
        "ssh_key": "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"
      }
    }
  ],
  "edges": [
    {
      "id": "e1",
      "source": "snet-app",
      "target": "nsg-app",
      "relationship": "protected_by"
    },
    {
      "id": "e2",
      "source": "snet-app",
      "target": "nat",
      "relationship": "egress_via"
    }
  ]
}
