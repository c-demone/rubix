{
  "version": "1.0.0",
  "metadata": {
    "id": "real-test-01-network-only",
    "name": "rt-01-network",
    "description": "Resource group, VNet, two subnets, NSGs and a route table. Free.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-11T00:00:00Z",
    "updated_at": "2026-12-11T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-rt-01",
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
      "name": "vnet-rt-01",
      "provider": "azure",
      "canvas": {
        "x": 20,
        "y": 40
      },
      "region": "canadacentral",
      "container_id": "rg",
      "properties": {
        "cidr_block": "10.40.0.0/16"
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
        "cidr_block": "10.40.1.0/24"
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
        "description": "App subnet: traffic inside the VNet only (Azure's default rules)."
      }
    },
    {
      "id": "snet-data",
      "type": "network.subnet",
      "name": "snet-data",
      "provider": "azure",
      "canvas": {
        "x": 320,
        "y": 40
      },
      "region": "canadacentral",
      "container_id": "vnet",
      "properties": {
        "cidr_block": "10.40.2.0/24"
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
      "container_id": "rg",
      "properties": {
        "description": "Data subnet: traffic inside the VNet only."
      }
    },
    {
      "id": "rt-app",
      "type": "network.route_table",
      "name": "rt-app",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "container_id": "rg",
      "properties": {
        "routes": [
          {
            "name": "on-prem-drop",
            "address_prefix": "192.168.0.0/16",
            "next_hop_type": "None"
          }
        ]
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
      "target": "rt-app",
      "relationship": "routed_by"
    }
  ]
}
