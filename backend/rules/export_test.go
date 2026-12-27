package rules

import (
	"sort"

	"cel.dev/cel-go/cel"
)

// FunctionNames lists the functions Rubix adds to CEL, for the docs test.
func FunctionNames() ([]string, error) {
	ours, err := newEnv(&state{})
	if err != nil {
		return nil, err
	}
	std, err := cel.NewEnv()
	if err != nil {
		return nil, err
	}
	var out []string
	for name := range ours.Functions() {
		if _, builtin := std.Functions()[name]; !builtin {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}
