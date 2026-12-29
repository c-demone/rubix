{
  "version": "2.0.0",
  "metadata": {
    "id": "lesson-08-exercise",
    "name": "lesson-08-exercise",
    "description": "Practice for lesson 8: one server a supplier can reach, which breaks the company's standard.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-27T00:00:00Z",
    "updated_at": "2026-12-27T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-apps",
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
      "name": "vnet-apps",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0,
        "width": 864,
        "height": 240
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "cidr_block": "10.40.0.0/16"
      }
    },
    {
      "id": "snet-office",
      "type": "network.subnet",
      "name": "snet-office",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56,
        "width": 264,
        "height": 160
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "cidr_block": "10.40.1.0/24"
      }
    },
    {
      "id": "nsg-office",
      "type": "network.security_group",
      "name": "nsg-office",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "SSH from the office",
        "ingress": [
          {
            "action": "allow",
            "cidr": "10.20.0.0/16",
            "from_port": 22,
            "name": "ssh",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    },
    {
      "id": "vm-payroll",
      "type": "compute.virtual_machine",
      "name": "vm-payroll",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56
      },
      "region": "canadacentral",
      "container_id": "snet-office",
      "properties": {
        "azure": {
          "size": "Standard_B1s"
        },
        "os": "ubuntu-22.04",
        "ssh_key": "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"
      }
    },
    {
      "id": "snet-partner",
      "type": "network.subnet",
      "name": "snet-partner",
      "provider": "azure",
      "canvas": {
        "x": 300,
        "y": 56,
        "width": 264,
        "height": 160
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "cidr_block": "10.40.2.0/24"
      }
    },
    {
      "id": "nsg-partner",
      "type": "network.security_group",
      "name": "nsg-partner",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "SSH for the supplier who looks after billing",
        "ingress": [
          {
            "action": "allow",
            "cidr": "203.0.113.0/24",
            "from_port": 22,
            "name": "ssh",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    },
    {
      "id": "vm-billing",
      "type": "compute.virtual_machine",
      "name": "vm-billing",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56
      },
      "region": "canadacentral",
      "container_id": "snet-partner",
      "properties": {
        "azure": {
          "size": "Standard_B1s"
        },
        "os": "ubuntu-22.04",
        "ssh_key": "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"
      }
    },
    {
      "id": "snet-web",
      "type": "network.subnet",
      "name": "snet-web",
      "provider": "azure",
      "canvas": {
        "x": 576,
        "y": 56,
        "width": 264,
        "height": 160
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "cidr_block": "10.40.3.0/24"
      }
    },
    {
      "id": "nsg-web",
      "type": "network.security_group",
      "name": "nsg-web",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "HTTPS from the internet",
        "ingress": [
          {
            "action": "allow",
            "cidr": "0.0.0.0/0",
            "from_port": 443,
            "name": "https",
            "protocol": "tcp",
            "to_port": 443
          }
        ]
      }
    },
    {
      "id": "vm-site",
      "type": "compute.virtual_machine",
      "name": "vm-site",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56
      },
      "region": "canadacentral",
      "container_id": "snet-web",
      "properties": {
        "azure": {
          "size": "Standard_B1s"
        },
        "os": "ubuntu-22.04",
        "ssh_key": "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"
      }
    },
    {
      "id": "nat",
      "type": "network.nat_gateway",
      "name": "nat-apps",
      "provider": "azure",
      "canvas": {
        "x": 336,
        "y": 288
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Fixed outbound address for updates."
      }
    }
  ],
  "edges": [
    {
      "id": "e1",
      "source": "snet-office",
      "target": "vnet",
      "relationship": "belongs_to"
    },
    {
      "id": "e2",
      "source": "vm-payroll",
      "target": "snet-office",
      "relationship": "deployed_in"
    },
    {
      "id": "e3",
      "source": "snet-office",
      "target": "nsg-office",
      "relationship": "protected_by"
    },
    {
      "id": "e4",
      "source": "snet-office",
      "target": "nat",
      "relationship": "egress_via"
    },
    {
      "id": "e5",
      "source": "snet-partner",
      "target": "vnet",
      "relationship": "belongs_to"
    },
    {
      "id": "e6",
      "source": "vm-billing",
      "target": "snet-partner",
      "relationship": "deployed_in"
    },
    {
      "id": "e7",
      "source": "snet-partner",
      "target": "nsg-partner",
      "relationship": "protected_by"
    },
    {
      "id": "e8",
      "source": "snet-partner",
      "target": "nat",
      "relationship": "egress_via"
    },
    {
      "id": "e9",
      "source": "snet-web",
      "target": "vnet",
      "relationship": "belongs_to"
    },
    {
      "id": "e10",
      "source": "vm-site",
      "target": "snet-web",
      "relationship": "deployed_in"
    },
    {
      "id": "e11",
      "source": "snet-web",
      "target": "nsg-web",
      "relationship": "protected_by"
    },
    {
      "id": "e12",
      "source": "snet-web",
      "target": "nat",
      "relationship": "egress_via"
    }
  ]
}
