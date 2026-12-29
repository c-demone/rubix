{
  "version": "2.0.0",
  "metadata": {
    "id": "first-rule",
    "name": "first-rule",
    "description": "One network security group per case the worked example in docs/first-rule.md has to get right.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-27T00:00:00Z",
    "updated_at": "2026-12-27T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-first-rule",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral"
    },
    {
      "id": "nsg-office",
      "type": "network.security_group",
      "name": "nsg-office",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 40
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
            "cidr": "10.20.0.0/16",
            "from_port": 22,
            "name": "ssh-office",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    },
    {
      "id": "nsg-web",
      "type": "network.security_group",
      "name": "nsg-web",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 110
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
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
      "id": "nsg-new",
      "type": "network.security_group",
      "name": "nsg-new",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 180
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example"
      }
    },
    {
      "id": "nsg-open",
      "type": "network.security_group",
      "name": "nsg-open",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 250
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
            "cidr": "0.0.0.0/0",
            "from_port": 22,
            "name": "ssh",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    },
    {
      "id": "nsg-deny",
      "type": "network.security_group",
      "name": "nsg-deny",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 320
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
            "action": "deny",
            "cidr": "0.0.0.0/0",
            "from_port": 22,
            "name": "no-ssh",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    },
    {
      "id": "nsg-range",
      "type": "network.security_group",
      "name": "nsg-range",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 390
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
            "cidr": "0.0.0.0/0",
            "from_port": 20,
            "name": "admin",
            "protocol": "tcp",
            "to_port": 25
          }
        ]
      }
    },
    {
      "id": "nsg-all-ports",
      "type": "network.security_group",
      "name": "nsg-all-ports",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 460
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
            "cidr": "0.0.0.0/0",
            "from_port": 0,
            "name": "anything",
            "protocol": "tcp",
            "to_port": 0
          }
        ]
      }
    },
    {
      "id": "nsg-partner",
      "type": "network.security_group",
      "name": "nsg-partner",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 530
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
            "cidr": "203.0.113.0/24",
            "from_port": 22,
            "name": "ssh-partner",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    },
    {
      "id": "nsg-any-source",
      "type": "network.security_group",
      "name": "nsg-any-source",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 600
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
            "cidr": "*",
            "from_port": 22,
            "name": "ssh",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    },
    {
      "id": "nsg-vnet",
      "type": "network.security_group",
      "name": "nsg-vnet",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 670
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
            "cidr": "VirtualNetwork",
            "from_port": 22,
            "name": "ssh",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    },
    {
      "id": "nsg-nearly",
      "type": "network.security_group",
      "name": "nsg-nearly",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 740
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Test case for the worked example",
        "ingress": [
          {
            "cidr": "10.0.0.0/7",
            "from_port": 22,
            "name": "ssh-wide",
            "protocol": "tcp",
            "to_port": 22
          }
        ]
      }
    }
  ],
  "edges": []
}
