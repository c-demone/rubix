package keystore

import (
	"strings"
	"testing"
)

func TestSplitJoin(t *testing.T) {
	for _, n := range []int{0, 1, chunkSize - 1, chunkSize, chunkSize + 1, 3*chunkSize + 7, 9000} {
		v := strings.Repeat("x", n)
		parts := split(v)
		for _, p := range parts {
			if len(p) > chunkSize {
				t.Fatalf("n=%d: chunk of %d bytes", n, len(p))
			}
		}
		if strings.Join(parts, "") != v {
			t.Fatalf("n=%d: join differs", n)
		}
		want := (n + chunkSize - 1) / chunkSize
		if want == 0 {
			want = 1
		}
		if len(parts) != want {
			t.Fatalf("n=%d: %d chunks, want %d", n, len(parts), want)
		}
	}
}

func TestChunkNamesAndCount(t *testing.T) {
	if chunkName("cid/secret", 0) != "cid/secret" || chunkName("cid/secret", 12) != "cid/secret#12" {
		t.Fatal("chunk names")
	}
	for in, want := range map[string]int{"": 1, "1": 1, "3": 3, "12": 12, "x": 1, "0": 1} {
		if got := parseCount(in); got != want {
			t.Errorf("parseCount(%q) = %d, want %d", in, got, want)
		}
	}
}
