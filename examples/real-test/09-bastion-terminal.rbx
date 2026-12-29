{
  "version": "2.0.0",
  "metadata": {
    "id": "real-test-09-bastion-terminal",
    "name": "rt-09-terminal",
    "description": "Bastion Standard with Native client and a B1s VM: Open terminal from Rubix. About USD 0.36/h; destroy within the hour.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-11T00:00:00Z",
    "updated_at": "2026-12-11T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-rt-09",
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
      "name": "vnet-rt-09",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0,
        "width": 672,
        "height": 244
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "cidr_block": "10.49.0.0/16"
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
        "cidr_block": "10.49.1.0/24"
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
        "description": "SSH from Azure Bastion only.",
        "ingress": [
          {
            "action": "allow",
            "cidr": "10.49.255.0/26",
            "description": "AzureBastionSubnet",
            "from_port": 22,
            "name": "ssh-from-bastion",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    },
    {
      "id": "nat",
      "type": "network.nat_gateway",
      "name": "nat-rt-09",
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
      "name": "vm-rt-09",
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
      "id": "bsnet",
      "type": "network.subnet",
      "name": "AzureBastionSubnet",
      "provider": "azure",
      "canvas": {
        "x": 348,
        "y": 56,
        "width": 300,
        "height": 164
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "cidr_block": "10.49.255.0/26"
      }
    },
    {
      "id": "bas",
      "type": "network.bastion",
      "name": "bas-rt-09",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56
      },
      "region": "canadacentral",
      "container_id": "bsnet",
      "properties": {
        "azure": {
          "bastion_sku": "standard",
          "bastion_tunneling": true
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
