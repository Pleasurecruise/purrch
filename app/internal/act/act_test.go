package act

import "testing"

func TestRegistry(t *testing.T) {
	seen := map[Act]bool{}
	cats := map[Category]bool{}
	for _, g := range Groups {
		if cats[g.Category] || len(g.Acts) == 0 {
			t.Errorf("category %s repeated or empty", g.Category)
		}
		cats[g.Category] = true
		for _, a := range g.Acts {
			if seen[a] {
				t.Errorf("act %s in two places", a)
			}
			seen[a] = true
			if CategoryOf(a) != g.Category {
				t.Errorf("act %s: category %s", a, CategoryOf(a))
			}
		}
	}
	if len(All()) != len(seen) || CategoryOf("fly") != "" {
		t.Error("All or CategoryOf disagree with Groups")
	}
}
