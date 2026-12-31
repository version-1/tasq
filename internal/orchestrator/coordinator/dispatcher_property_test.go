package coordinator

import (
	"slices"
	"testing"

	"pgregory.net/rapid"
)

func TestPropertyRunClaims(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		d := Dispatcher{claimed: make(map[string]runClaim)}
		var held []string
		steps := rapid.IntRange(1, 50).Draw(t, "steps")
		for range steps {
			id := rapid.SampledFrom([]string{"a", "b", "c"}).Draw(t, "run")
			index := slices.Index(held, id)
			if rapid.Bool().Draw(t, "claim") {
				if got := d.claim(id); got != (index < 0) {
					t.Fatalf("claim(%q) = %v, held = %v", id, got, held)
				}
				if index < 0 {
					held = append(held, id)
				}
			} else {
				d.release(id)
				if index >= 0 {
					held = slices.Delete(held, index, index+1)
				}
			}
			if got := d.claimedCount(); got != len(held) {
				t.Fatalf("held %d runs, want %v", got, held)
			}
		}
	})
}
