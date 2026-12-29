{
  "version": "2.0.0",
  "metadata": {
    "id": "real-test-05-peering",
    "name": "rt-05-peering",
    "description": "Two small VNets peered (both halves). Free apart from data transfer.",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "2026-12-11T00:00:00Z",
    "updated_at": "2026-12-11T00:00:00Z"
  },
  "resources": [
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg-rt-05",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral"
    },
    {
      "id": "hub",
      "type": "network.vpc",
      "name": "vnet-rt-05-hub",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0,
        "width": 348,
        "height": 160
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "cidr_block": "10.44.0.0/16"
      }
    },
    {
      "id": "snet-hub",
      "type": "network.subnet",
      "name": "snet-hub",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56,
        "width": 300,
        "height": 80
      },
      "region": "canadacentral",
      "container_id": "hub",
      "properties": {
        "cidr_block": "10.44.1.0/24"
      }
    },
    {
      "id": "spoke",
      "type": "network.vpc",
      "name": "vnet-rt-05-spoke",
      "provider": "azure",
      "canvas": {
        "x": 372,
        "y": 0,
        "width": 348,
        "height": 160
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "cidr_block": "10.45.0.0/16"
      }
    },
    {
      "id": "snet-spoke",
      "type": "network.subnet",
      "name": "snet-spoke",
      "provider": "azure",
      "canvas": {
        "x": 24,
        "y": 56,
        "width": 300,
        "height": 80
      },
      "region": "canadacentral",
      "container_id": "spoke",
      "properties": {
        "cidr_block": "10.45.1.0/24"
      }
    },
    {
      "id": "nsg",
      "type": "network.security_group",
      "name": "nsg-rt-05",
      "provider": "azure",
      "canvas": {
        "x": 0,
        "y": 0
      },
      "region": "canadacentral",
      "resource_group": "rg",
      "properties": {
        "description": "Inside the VNets only."
      }
    }
  ],
  "edges": [
    {
      "id": "e1",
      "source": "snet-hub",
      "target": "nsg",
      "relationship": "protected_by"
    },
    {
      "id": "e2",
      "source": "snet-spoke",
      "target": "nsg",
      "relationship": "protected_by"
    },
    {
      "id": "e3",
      "source": "hub",
      "target": "spoke",
      "relationship": "peered_with"
    }
  ]
}
