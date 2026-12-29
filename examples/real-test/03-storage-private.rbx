{
  "version": "2.0.0",
  "metadata": {
    "id": "real-test-03-storage-private",
    "name": "rt-03-storage",
    "description": "Private-only storage account with a blob private endpoint, read by a VM's identity; logs to Log Analytics.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-11T00:00:00Z",
    "updated_at": "2026-12-11T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-rt-03",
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
      "name": "vnet-rt-03",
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
        "cidr_block": "10.42.0.0/16"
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
        "cidr_block": "10.42.1.0/24"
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
      "id": "snet-data",
      "type": "network.subnet",
      "name": "snet-data",
      "provider": "azure",
      "canvas": {
        "x": 348,
        "y": 56,
        "width": 300,
        "height": 116
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "cidr_block": "10.42.2.0/24"
      }
    },
    {
      "id": "nsg-data",
      "type": "network.security_group",
      "name": "nsg-data",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Data subnet: traffic inside the VNet only."
      }
    },
    {
      "id": "nat",
      "type": "network.nat_gateway",
      "name": "nat-rt-03",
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
      "name": "vm-rt-03",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56
      },
      "region": "canadacentral",
      "container_id": "snet-app",
      "properties": {
        "azure": {
          "identity_type": "system_assigned",
          "size": "Standard_B1s"
        },
        "os": "ubuntu-22.04",
        "ssh_key": "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"
      }
    },
    {
      "id": "st",
      "type": "storage.object",
      "name": "strt03data",
      "provider": "azure",
      "canvas": {
        "x": 244,
        "y": 268
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "azure": {
          "account_replication": "LRS",
          "storage_network": "private"
        },
        "storage_class": "standard"
      }
    },
    {
      "id": "pe",
      "type": "network.private_endpoint",
      "name": "pe-strt03-blob",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56
      },
      "region": "canadacentral",
      "container_id": "snet-data",
      "properties": {
        "azure": {
          "pe_subresource": "blob"
        }
      }
    },
    {
      "id": "zone",
      "type": "network.private_dns_zone",
      "name": "privatelink.blob.core.windows.net",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "resource_group": "rg"
    },
    {
      "id": "log",
      "type": "management.log_analytics",
      "name": "log-rt-03",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 376
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "azure": {
          "log_daily_cap_gb": 1
        },
        "log_retention_days": 30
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
      "source": "snet-data",
      "target": "nsg-data",
      "relationship": "protected_by"
    },
    {
      "id": "e3",
      "source": "snet-app",
      "target": "nat",
      "relationship": "egress_via"
    },
    {
      "id": "e4",
      "source": "pe",
      "target": "st",
      "relationship": "private_link_to"
    },
    {
      "id": "e5",
      "source": "pe",
      "target": "zone",
      "relationship": "registers_in"
    },
    {
      "id": "e6",
      "source": "zone",
      "target": "vnet",
      "relationship": "linked_to"
    },
    {
      "id": "e7",
      "source": "vm",
      "target": "st",
      "relationship": "reads_from"
    }
  ]
}
