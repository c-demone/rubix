package rules

import (
	"reflect"
	"strings"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"
	"cel.dev/cel-go/common/types/traits"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/netmodel"
)

// costLimit stops an expression that does too much work, such as a deep
// comprehension over a large list. Ordinary rules use a few hundred.
const costLimit = 1_000_000

// state is what the functions see while the engine checks one diagram. The
// engine checks one diagram at a time (it holds a lock), so the functions
// can share it.
type state struct {
	ix  *graph.Index
	net *netmodel.Model
	// reached is the last reachable() call that came back true while the
	// current rule was evaluated, so the finding can show its path.
	reached *netmodel.Result
	// grants are the diagram's role assignments (ir.Grants).
	grants []ir.Grant
}

// Functions rules can call. Each is documented in docs/rules.md; add new
// ones here and there together.
//
//	reachable(src, dst, port)          bool  can src reach dst on TCP port
//	reachable(src, dst, port, proto)   bool  ... on "tcp", "udp", "icmp" or "*"
//	exposed(resource)                  bool  the internet can reach it on some port
//	protected(resource)                bool  an NSG filters its traffic (its own or its subnet's)
//	has_edge(resource, relationship)   bool  it has a drawn connection of that kind
//	linked(resource, relationship)     list  the resources it connects to that way
//	linked_from(resource, relationship) list the resources that connect to it that way
//	caf_prefix(type)                   string  the Azure naming prefix for a type, or ""
//	egress(resource)                   string  how a VM reaches the internet: "virtual_appliance",
//	                                           "none", "nat_gateway", "public_ip" or "default_outbound"
//	next_hop(resource)                 bool    a route table sends traffic to this VM (an appliance)
//	asymmetric(resource)               bool    the internet reaches it directly, but its 0.0.0.0/0
//	                                           route sends the replies through an appliance or nowhere
//	subnet_bits(resource)              int     prefix length of its subnet (24 for a /24), or 0
//	roles(resource)                    list    names of the roles it holds (including ones "reads from" grants)
//	granted(resource)                  list    names of the roles granted on it (it's the scope)
//	firewall_blocks(resource, names)   list    the names (of a list of domain names) a VM can't reach
//	                                           on HTTPS because the Azure Firewall its traffic goes
//	                                           through doesn't allow them; [] when there's no firewall
//	entra_sign_in_names(resource)      list    the domain names Entra sign-in needs from a VM
//	has_identity(resource)             bool    it has a system-assigned identity or uses a managed identity
//	cidr_within(inner, outer)          bool    every address in inner is also in outer
//	bastion_nsg_missing(resource)      list    the rules Azure Bastion needs that its subnet's NSG lacks
//	parent(resource)                   map     the box it sits in (a VM's subnet), or {"type": ""} outside a network
//	group(resource)                    map     the resource group it deploys into, or {"type": ""} when it has none
//
// src and dst are a resource (as in `resource`), a resource id, or "internet".
func newEnv(s *state) (*cel.Env, error) {
	return cel.NewEnv(
		cel.Variable("resource", cel.MapType(cel.StringType, cel.DynType)),
		cel.Variable("diagram", cel.MapType(cel.StringType, cel.DynType)),
		cel.CrossTypeNumericComparisons(true),

		cidrWithin(),
		cel.Function("reachable",
			cel.Overload("reachable_dyn_dyn_int", []*cel.Type{cel.DynType, cel.DynType, cel.IntType}, cel.BoolType,
				cel.FunctionBinding(func(a ...ref.Val) ref.Val { return s.reachable(a[0], a[1], a[2], types.String("tcp")) })),
			cel.Overload("reachable_dyn_dyn_int_string", []*cel.Type{cel.DynType, cel.DynType, cel.IntType, cel.StringType}, cel.BoolType,
				cel.FunctionBinding(func(a ...ref.Val) ref.Val { return s.reachable(a[0], a[1], a[2], a[3]) })),
		),
		cel.Function("exposed",
			cel.Overload("exposed_dyn", []*cel.Type{cel.DynType}, cel.BoolType,
				cel.UnaryBinding(s.exposed))),
		cel.Function("bastion_nsg_missing",
			cel.Overload("bastion_nsg_missing_dyn", []*cel.Type{cel.DynType}, cel.ListType(cel.StringType),
				cel.UnaryBinding(func(r ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					names := []string{}
					for _, e := range s.ix.Out(id, ir.RelProtectedBy) {
						if nsg, ok := s.ix.Resource(e.Target); ok {
							in, out := ir.BastionNSGMissing(nsg)
							for _, x := range append(in, out...) {
								names = append(names, x.Name)
							}
						}
					}
					return types.DefaultTypeAdapter.NativeToValue(names)
				}))),
		cel.Function("protected",
			cel.Overload("protected_dyn", []*cel.Type{cel.DynType}, cel.BoolType,
				cel.UnaryBinding(s.protected))),
		cel.Function("egress",
			cel.Overload("egress_dyn", []*cel.Type{cel.DynType}, cel.StringType,
				cel.UnaryBinding(s.egress))),
		cel.Function("next_hop",
			cel.Overload("next_hop_dyn", []*cel.Type{cel.DynType}, cel.BoolType,
				cel.UnaryBinding(s.nextHop))),
		cel.Function("asymmetric",
			cel.Overload("asymmetric_dyn", []*cel.Type{cel.DynType}, cel.BoolType,
				cel.UnaryBinding(func(r ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					_, ok := s.net.Asymmetric(id)
					return types.Bool(ok)
				}))),
		cel.Function("subnet_bits",
			cel.Overload("subnet_bits_dyn", []*cel.Type{cel.DynType}, cel.IntType,
				cel.UnaryBinding(func(r ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					return types.Int(s.net.SubnetBits(id))
				}))),
		cel.Function("roles",
			cel.Overload("roles_dyn", []*cel.Type{cel.DynType}, cel.ListType(cel.StringType),
				cel.UnaryBinding(func(r ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					out := []string{}
					for _, g := range s.grants {
						if g.Principal == id {
							out = append(out, g.Role)
						}
					}
					return types.DefaultTypeAdapter.NativeToValue(out)
				}))),
		cel.Function("granted",
			cel.Overload("granted_dyn", []*cel.Type{cel.DynType}, cel.ListType(cel.StringType),
				cel.UnaryBinding(func(r ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					out := []string{}
					for _, g := range s.grants {
						if g.Scope == id {
							out = append(out, g.Role)
						}
					}
					return types.DefaultTypeAdapter.NativeToValue(out)
				}))),
		cel.Function("firewall_blocks",
			cel.Overload("firewall_blocks_dyn_list", []*cel.Type{cel.DynType, cel.ListType(cel.StringType)}, cel.ListType(cel.StringType),
				cel.BinaryBinding(func(r, names ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					l, cerr := names.ConvertToNative(reflectStrings)
					if cerr != nil {
						return types.NewErr("firewall_blocks: %v", cerr)
					}
					_, missing := s.net.FirewallBlocks(id, l.([]string))
					if missing == nil {
						missing = []string{}
					}
					return types.DefaultTypeAdapter.NativeToValue(missing)
				}))),
		cel.Function("entra_sign_in_names",
			cel.Overload("entra_sign_in_names_dyn", []*cel.Type{cel.DynType}, cel.ListType(cel.StringType),
				cel.UnaryBinding(func(r ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					res, _ := s.ix.Resource(id)
					return types.DefaultTypeAdapter.NativeToValue(ir.EntraSignInNames(res))
				}))),
		cel.Function("has_identity",
			cel.Overload("has_identity_dyn", []*cel.Type{cel.DynType}, cel.BoolType,
				cel.UnaryBinding(func(r ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					res, ok := s.ix.Resource(id)
					return types.Bool(ok && (ir.HasSystemIdentity(res) || len(s.ix.Out(id, ir.RelUsesIdentity)) > 0))
				}))),
		cel.Function("linked_from",
			cel.Overload("linked_from_dyn_string", []*cel.Type{cel.DynType, cel.StringType}, cel.ListType(cel.DynType),
				cel.BinaryBinding(func(r, rel ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					name, ok := rel.(types.String)
					if !ok {
						return types.MaybeNoSuchOverloadErr(rel)
					}
					out := []map[string]any{}
					for _, e := range s.ix.In(id, ir.Relationship(name)) {
						if src, ok := s.ix.Resource(e.Source); ok {
							out = append(out, toMap(src))
						}
					}
					return types.DefaultTypeAdapter.NativeToValue(out)
				}))),
		// --8<-- [start:has-edge]
		cel.Function("has_edge",
			cel.Overload("has_edge_dyn_string", []*cel.Type{cel.DynType, cel.StringType}, cel.BoolType,
				cel.BinaryBinding(func(r, rel ref.Val) ref.Val {
					list, err := s.linked(r, rel)
					if err != nil {
						return err
					}
					return types.Bool(len(list) > 0)
				}))),
		// --8<-- [end:has-edge]
		cel.Function("linked",
			cel.Overload("linked_dyn_string", []*cel.Type{cel.DynType, cel.StringType}, cel.ListType(cel.MapType(cel.StringType, cel.DynType)),
				cel.BinaryBinding(func(r, rel ref.Val) ref.Val {
					list, err := s.linked(r, rel)
					if err != nil {
						return err
					}
					out := make([]any, len(list))
					for i, x := range list {
						out[i] = toMap(x)
					}
					return types.DefaultTypeAdapter.NativeToValue(out)
				}))),
		cel.Function("parent",
			cel.Overload("parent_dyn", []*cel.Type{cel.DynType}, cel.MapType(cel.StringType, cel.DynType),
				cel.UnaryBinding(func(r ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					if res, ok := s.ix.Resource(id); ok {
						if p, ok := s.ix.Resource(res.ContainerID); ok {
							return types.DefaultTypeAdapter.NativeToValue(toMap(p))
						}
					}
					return types.DefaultTypeAdapter.NativeToValue(map[string]any{"type": "", "properties": map[string]any{}})
				}))),
		cel.Function("group",
			cel.Overload("group_dyn", []*cel.Type{cel.DynType}, cel.MapType(cel.StringType, cel.DynType),
				cel.UnaryBinding(func(r ref.Val) ref.Val {
					id, err := endpoint(r)
					if err != nil {
						return err
					}
					if g, ok := s.ix.Resource(ir.GroupIn(id, s.ix.Resource)); ok {
						return types.DefaultTypeAdapter.NativeToValue(toMap(g))
					}
					return types.DefaultTypeAdapter.NativeToValue(map[string]any{"type": "", "properties": map[string]any{}})
				}))),
		cel.Function("caf_prefix",
			cel.Overload("caf_prefix_string", []*cel.Type{cel.StringType}, cel.StringType,
				cel.UnaryBinding(func(t ref.Val) ref.Val {
					str, ok := t.(types.String)
					if !ok {
						return types.MaybeNoSuchOverloadErr(t)
					}
					return types.String(cafPrefix[ir.ResourceType(str)])
				}))),
	)
}

// cafPrefix: Azure Cloud Adoption Framework abbreviations for the types
// Rubix supports.
var cafPrefix = map[ir.ResourceType]string{
	ir.TypeResourceGroup:   "rg-",
	ir.TypeVPC:             "vnet-",
	ir.TypeSubnet:          "snet-",
	ir.TypeSecurityGroup:   "nsg-",
	ir.TypeLoadBalancer:    "lb-",
	ir.TypeVirtualMachine:  "vm-",
	ir.TypeBlockStorage:    "disk-",
	ir.TypeObjectStorage:   "st",
	ir.TypeFileShare:       "share-",
	ir.TypeManagedIdentity: "id-",
	ir.TypeLogAnalytics:    "log-",
	ir.TypeKeyVault:        "kv-",
}

var reflectStrings = reflect.TypeOf([]string{})

// endpoint turns a function argument into a resource id or "internet".
func endpoint(v ref.Val) (string, ref.Val) {
	switch x := v.(type) {
	case types.String:
		if strings.EqualFold(string(x), netmodel.Internet) {
			return netmodel.Internet, nil
		}
		return string(x), nil
	case traits.Indexer:
		if id, ok := x.Get(types.String("id")).(types.String); ok {
			return string(id), nil
		}
	}
	return "", types.NewErr("expected a resource, a resource id or \"internet\", got %s", v.Type().TypeName())
}

func (s *state) reachable(src, dst, port, proto ref.Val) ref.Val {
	from, err := endpoint(src)
	if err != nil {
		return err
	}
	to, err := endpoint(dst)
	if err != nil {
		return err
	}
	p, ok := port.(types.Int)
	if !ok || p < 0 || p > 65535 {
		return types.NewErr("port must be a number from 0 to 65535")
	}
	pr, ok := proto.(types.String)
	if !ok {
		return types.MaybeNoSuchOverloadErr(proto)
	}
	res := s.net.Reachable(from, to, int(p), string(pr))
	if res.Allowed {
		s.reached = &res
	}
	return types.Bool(res.Allowed)
}

func (s *state) exposed(r ref.Val) ref.Val {
	id, err := endpoint(r)
	if err != nil {
		return err
	}
	for _, e := range s.net.ExposedToInternet() {
		if e.VM == id {
			return types.True
		}
	}
	return types.False
}

// linked returns the resources r has edges of one relationship to; for a
// symmetric relationship (peered_with), edges in either direction.
func (s *state) linked(r, rel ref.Val) ([]ir.Resource, ref.Val) {
	id, err := endpoint(r)
	if err != nil {
		return nil, err
	}
	name, ok := rel.(types.String)
	if !ok {
		return nil, types.MaybeNoSuchOverloadErr(rel)
	}
	rule, known := ir.RelationshipRuleFor(ir.Relationship(name))
	if !known {
		return nil, types.NewErr("unknown relationship %q", string(name))
	}
	var out []ir.Resource
	for _, e := range s.ix.Out(id, ir.Relationship(name)) {
		if t, ok := s.ix.Resource(e.Target); ok {
			out = append(out, t)
		}
	}
	if rule.Symmetric { // a peering drawn from the other VNet counts too
		for _, e := range s.ix.In(id, ir.Relationship(name)) {
			if t, ok := s.ix.Resource(e.Source); ok {
				out = append(out, t)
			}
		}
	}
	return out, nil
}

// protected says an NSG filters a VM's traffic: on its network interface or
// on its subnet. For a subnet, whether it has its own NSG.
func (s *state) protected(r ref.Val) ref.Val {
	id, err := endpoint(r)
	if err != nil {
		return err
	}
	return types.Bool(s.net.Protected(id))
}

// egress says how a VM's internet traffic leaves its subnet: through a virtual
// appliance, nowhere (a None route), its subnet's NAT gateway, its own public
// IP, or Azure's default outbound access.
func (s *state) egress(r ref.Val) ref.Val {
	id, err := endpoint(r)
	if err != nil {
		return err
	}
	return types.String(s.net.EgressIP(id).Kind)
}

// nextHop: a route table points at this VM's fixed address.
func (s *state) nextHop(r ref.Val) ref.Val {
	id, err := endpoint(r)
	if err != nil {
		return err
	}
	return types.Bool(s.net.NextHop(id))
}
