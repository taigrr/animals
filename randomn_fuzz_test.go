package animals_test

import (
	"testing"

	"github.com/taigrr/animals"
)

func FuzzRandomNContract(f *testing.F) {
	count := animals.Count()
	maxInt := int(^uint(0) >> 1)
	for _, size := range []int{-maxInt - 1, -1, 0, 1, count - 1, count, count + 1, maxInt} {
		f.Add(size)
	}

	// Snapshot the public list rather than using Contains as the membership
	// oracle: a sample must contain only names exposed by Names.
	known := make(map[string]bool, count)
	for _, name := range animals.Names() {
		known[name] = true
	}

	f.Fuzz(func(t *testing.T, size int) {
		sample := animals.RandomN(size)
		if size <= 0 {
			if sample != nil {
				t.Fatalf("RandomN(%d) = %v, want nil", size, sample)
			}
			return
		}
		want := min(size, count)
		if len(sample) != want {
			t.Fatalf("RandomN(%d) length = %d, want %d", size, len(sample), want)
		}
		seen := make(map[string]bool, want)
		for _, name := range sample {
			if !known[name] {
				t.Fatalf("RandomN(%d) returned unknown name %q", size, name)
			}
			if seen[name] {
				t.Fatalf("RandomN(%d) returned duplicate name %q", size, name)
			}
			seen[name] = true
		}
	})
}
