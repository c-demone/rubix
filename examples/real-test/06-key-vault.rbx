{
  "version": "2.0.0",
  "metadata": {
    "id": "real-test-06-key-vault",
    "name": "rt-06-key-vault",
    "description": "RBAC-only Key Vault, private only, with a vault private endpoint; audit logs to Log Analytics.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-11T00:00:00Z",
    "updated_at": "2026-12-11T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-rt-06",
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
      "name": "vnet-rt-06",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0,
        "width": 672,
        "height": 196
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "cidr_block": "10.46.0.0/16"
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
        "height": 80
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "cidr_block": "10.46.1.0/24"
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
        "cidr_block": "10.46.2.0/24"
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
      "id": "kv",
      "type": "security.key_vault",
      "name": "kv-rt-06-demo",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 220
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "azure": {
          "kv_network": "private"
        }
      }
    },
    {
      "id": "pe",
      "type": "network.private_endpoint",
      "name": "pe-kv-rt-06",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56
      },
      "region": "canadacentral",
      "container_id": "snet-data",
      "properties": {
        "azure": {
          "pe_subresource": "vault"
        }
      }
    },
    {
      "id": "zone",
      "type": "network.private_dns_zone",
      "name": "privatelink.vaultcore.azure.net",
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
      "name": "log-rt-06",
      "provider": "azure",
      "canvas": {
        "x": 244,
        "y": 220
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
      "source": "pe",
      "target": "kv",
      "relationship": "private_link_to"
    },
    {
      "id": "e4",
      "source": "pe",
      "target": "zone",
      "relationship": "registers_in"
    },
    {
      "id": "e5",
      "source": "zone",
      "target": "vnet",
      "relationship": "linked_to"
    }
  ]
}
