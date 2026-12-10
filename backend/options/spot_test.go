package options

import "testing"

func TestNoSpot(t *testing.T) {
	for _, c := range []struct {
		size, capable string
		want          bool
	}{
		{"Standard_B2s", "", true}, {"Standard_D2s_v5", "", false},
		{"Standard_D2s_v5", "False", true}, {"Standard_B2s", "True", false},
	} {
		if got := noSpot(c.size, c.capable); got != c.want {
			t.Errorf("noSpot(%q, %q) = %v", c.size, c.capable, got)
		}
	}
}
