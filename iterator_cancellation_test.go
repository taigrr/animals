package animals_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/taigrr/animals"
)

// Invoke the callback directly so a broken iterator reports excess yields
// instead of relying on the range-over-function runtime panic.
func TestAllHonorsCancellationAtEveryPosition(t *testing.T) {
	want := animals.Names()
	for stopAfter := 1; stopAfter <= len(want); stopAfter++ {
		t.Run(strconv.Itoa(stopAfter), func(t *testing.T) {
			var got []string
			animals.All()(func(name string) bool {
				got = append(got, name)
				return len(got) < stopAfter
			})
			if !slices.Equal(got, want[:stopAfter]) {
				t.Fatalf("cancellation after %d yields: got %v, want %v", stopAfter, got, want[:stopAfter])
			}
		})
	}
}
