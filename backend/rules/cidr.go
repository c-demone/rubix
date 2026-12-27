package rules

import (
	"net/netip"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"

	"github.com/c-demone/rubix/backend/ir"
)

// docs/first-rule.md builds this function step by step and shows the parts
// between the markers.

// --8<-- [start:logic]

// within says whether every address in inner is also in outer. Each is a
// range (10.20.0.0/16), a single address (10.20.0.4) or * for everywhere.
// Which addresses a service tag such as Internet covers is up to Azure, so a
// tag is never inside a range.
func within(inner, outer string) (bool, error) {
	if ir.IsServiceTag(inner) {
		return false, nil
	}
	in, err := parseRange(inner)
	if err != nil {
		return false, err
	}
	out, err := parseRange(outer)
	if err != nil {
		return false, err
	}
	// Inside means: at least as small a range, starting inside the other.
	return in.Bits() >= out.Bits() && out.Contains(in.Addr()), nil
}

func parseRange(s string) (netip.Prefix, error) {
	if s == "*" {
		s = "0.0.0.0/0"
	}
	if a, err := netip.ParseAddr(s); err == nil {
		return netip.PrefixFrom(a, a.BitLen()), nil // one address
	}
	return netip.ParsePrefix(s)
}

// --8<-- [end:logic]

// --8<-- [start:binding]
func cidrWithin() cel.EnvOption {
	return cel.Function("cidr_within",
		cel.Overload("cidr_within_string_string",
			[]*cel.Type{cel.StringType, cel.StringType}, // takes two strings
			cel.BoolType, // gives true or false
			cel.BinaryBinding(func(inner, outer ref.Val) ref.Val {
				ok, err := within(string(inner.(types.String)), string(outer.(types.String)))
				if err != nil {
					return types.NewErr("cidr_within: %v", err)
				}
				return types.Bool(ok)
			})))
}

// --8<-- [end:binding]
