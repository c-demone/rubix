{
  "version": "2.0.0",
  "metadata": {
    "id": "real-test-04-bastion-dev",
    "name": "rt-04-bastion-dev",
    "description": "Bastion Developer (free) and a B1s VM with no public IP, reached from the Azure portal.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-11T00:00:00Z",
    "updated_at": "2026-12-11T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-rt-04",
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
      "name": "vnet-rt-04",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0,
        "width": 348,
        "height": 352
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "cidr_block": "10.43.0.0/16"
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
        "cidr_block": "10.43.1.0/24"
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
      "name": "nat-rt-04",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 376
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
      "name": "vm-rt-04",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56
      },
      "region": "canadacentral",
      "container_id": "snet-app",
      "properties": {
        "azure": {
          "size": "Standard_B1s"
        },
        "os": "ubuntu-22.04",
        "ssh_key": "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"
      }
    },
    {
      "id": "bas",
      "type": "network.bastion",
      "name": "bas-rt-04",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 244
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "azure": {
          "bastion_sku": "developer"
        }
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
