{
  "version": "1.0.0",
  "metadata": {
    "id": "lesson-04-exercise",
    "name": "lesson-04-exercise",
    "description": "Practice for lesson 4: three problems to find and fix.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-27T00:00:00Z",
    "updated_at": "2026-12-27T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-web",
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
      "name": "vnet-web",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 40
      },
      "region": "canadacentral",
      "container_id": "rg",
      "properties": {
        "cidr_block": "10.30.0.0/16"
      }
    },
    {
      "id": "snet-app",
      "type": "network.subnet",
      "name": "snet-app",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 40
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "cidr_block": "10.30.1.0/24"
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
      "container_id": "rg",
      "properties": {
        "description": "HTTP and HTTPS from the internet",
        "ingress": [
          {
            "name": "http",
            "protocol": "tcp",
            "from_port": 80,
            "to_port": 80,
            "cidr": "0.0.0.0/0",
            "action": "allow"
          },
          {
            "name": "https",
            "protocol": "tcp",
            "from_port": 443,
            "to_port": 443,
            "cidr": "0.0.0.0/0",
            "action": "allow"
          },
          {
            "name": "remote-desktop",
            "protocol": "tcp",
            "from_port": 3389,
            "to_port": 3389,
            "cidr": "0.0.0.0/0",
            "action": "allow"
          }
        ]
      }
    },
    {
      "id": "nat-web",
      "type": "network.nat_gateway",
      "name": "nat-web",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "container_id": "rg",
      "properties": {
        "description": "Fixed outbound address for package mirrors and updates. New VNets have no default outbound access."
      }
    },
    {
      "id": "lb",
      "type": "network.load_balancer",
      "name": "lb-web",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 40
      },
      "region": "canadacentral",
      "container_id": "snet-app",
      "properties": {
        "lb_type": "application",
        "port": 80,
        "protocol": "tcp"
      }
    },
    {
      "id": "vm-web1",
      "type": "compute.virtual_machine",
      "name": "vm-web-1",
      "provider": "azure",
      "canvas": {
        "x": 200,
        "y": 40
      },
      "region": "canadacentral",
      "container_id": "snet-app",
      "properties": {
        "size": "Standard_B1s",
        "os": "ubuntu-22.04",
        "ssh_key": "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"
      }
    },
    {
      "id": "vm-web2",
      "type": "compute.virtual_machine",
      "name": "vm-web-2",
      "provider": "azure",
      "canvas": {
        "x": 200,
        "y": 150
      },
      "region": "canadacentral",
      "container_id": "snet-app",
      "properties": {
        "size": "Standard_B1s",
        "os": "ubuntu-22.04",
        "ssh_key": "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY",
        "public_ip": true,
        "public_ip_sku": "Standard"
      }
    },
    {
      "id": "st",
      "type": "storage.object",
      "name": "stwebassets",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "container_id": "rg",
      "properties": {
        "storage_class": "standard",
        "account_replication": "LRS",
        "allow_blob_public_access": true
      }
    },
    {
      "id": "id-web",
      "type": "identity.managed_identity",
      "name": "id-web",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "container_id": "rg",
      "properties": {}
    }
  ],
  "edges": [
    {
      "id": "e1",
      "source": "vnet",
      "target": "rg",
      "relationship": "belongs_to"
    },
    {
      "id": "e2",
      "source": "snet-app",
      "target": "vnet",
      "relationship": "belongs_to"
    },
    {
      "id": "e3",
      "source": "nsg-app",
      "target": "rg",
      "relationship": "belongs_to"
    },
    {
      "id": "e4",
      "source": "lb",
      "target": "snet-app",
      "relationship": "deployed_in"
    },
    {
      "id": "e5",
      "source": "vm-web1",
      "target": "snet-app",
      "relationship": "deployed_in"
    },
    {
      "id": "e6",
      "source": "vm-web2",
      "target": "snet-app",
      "relationship": "deployed_in"
    },
    {
      "id": "e7",
      "source": "st",
      "target": "rg",
      "relationship": "belongs_to"
    },
    {
      "id": "e102",
      "source": "lb",
      "target": "vm-web1",
      "relationship": "routes_to"
    },
    {
      "id": "e103",
      "source": "lb",
      "target": "vm-web2",
      "relationship": "routes_to"
    },
    {
      "id": "e104",
      "source": "vm-web1",
      "target": "st",
      "relationship": "reads_from"
    },
    {
      "id": "e105",
      "source": "snet-app",
      "target": "nsg-app",
      "relationship": "protected_by"
    },
    {
      "id": "e106",
      "source": "nat-web",
      "target": "rg",
      "relationship": "belongs_to"
    },
    {
      "id": "e107",
      "source": "snet-app",
      "target": "nat-web",
      "relationship": "egress_via"
    },
    {
      "id": "e108",
      "source": "id-web",
      "target": "rg",
      "relationship": "belongs_to"
    },
    {
      "id": "e109",
      "source": "vm-web1",
      "target": "id-web",
      "relationship": "uses_identity"
    },
    {
      "id": "e110",
      "source": "vm-web2",
      "target": "id-web",
      "relationship": "uses_identity"
    },
    {
      "id": "e111",
      "source": "vm-web2",
      "target": "st",
      "relationship": "reads_from"
    }
  ]
}
