package ir

import "testing"

func withBastion(d Diagram, p Properties) Diagram {
	d.Resources = append(d.Resources,
		Resource{ID: "bassnet", Type: TypeSubnet, Name: BastionSubnetName, Provider: ProviderAzure, ContainerID: "vnet-1",
			Properties: Properties{CIDRBlock: "10.0.3.0/26"}},
		Resource{ID: "bas", Type: TypeBastion, Name: "bas-hub", Provider: ProviderAzure, ContainerID: "bassnet", Properties: p})
	return d
}

func TestBastion(t *testing.T) {
	assertValid(t, withBastion(validDiagram(), Properties{}))
	assertValid(t, withBastion(validDiagram(), Properties{BastionSKU: BastionStandard, BastionTunneling: true}))

	assertInvalid(t, withBastion(validDiagram(), Properties{BastionSKU: "gold"}), "SKU must be developer, basic, standard or premium")
	assertInvalid(t, withBastion(validDiagram(), Properties{BastionTunneling: true}), "the native client needs the Standard or Premium SKU")

	// Where it sits.
	wrong := withBastion(validDiagram(), Properties{})
	wrong.Resources[len(wrong.Resources)-2].Name = "snet-admin"
	assertInvalid(t, wrong, "must sit in a subnet named AzureBastionSubnet")
	small := withBastion(validDiagram(), Properties{})
	small.Resources[len(small.Resources)-2].Properties.CIDRBlock = "10.0.3.0/27"
	assertInvalid(t, small, "AzureBastionSubnet must be at least a /26")

	inVNet := withBastion(validDiagram(), Properties{})
	inVNet.Resources[len(inVNet.Resources)-1].ContainerID = "vnet-1"
	assertInvalid(t, inVNet, "only the Developer SKU sits in the virtual network directly")
	inVNet.Resources[len(inVNet.Resources)-1].Properties.BastionSKU = BastionDeveloper
	assertValid(t, inVNet)

	// The subnet is Bastion's alone.
	crowded := withBastion(validDiagram(), Properties{})
	crowded.Resources[3].ContainerID = "bassnet"
	assertInvalid(t, crowded, "AzureBastionSubnet is only for Azure Bastion")

	// One per virtual network.
	two := withBastion(validDiagram(), Properties{})
	two.Resources = append(two.Resources, Resource{ID: "bas2", Type: TypeBastion, Name: "bas-2", Provider: ProviderAzure,
		ContainerID: "vnet-1", Properties: Properties{BastionSKU: BastionDeveloper}})
	assertInvalid(t, two, "one Bastion per virtual network")
}
