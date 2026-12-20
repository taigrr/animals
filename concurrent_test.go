package animals_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/taigrr/animals"
)

// Exercise readers alongside mutations of caller-owned results. In particular,
// sampling must not shuffle shared data while searches or iterators read it.
func TestConcurrentQueriesAndSampling(t *testing.T) {
	baseline := slices.Clone(animals.Names())
	var cats []string
	for _, name := range baseline {
		if len(name) >= 3 && name[:3] == "cat" {
			cats = append(cats, name)
		}
	}
	sequence := animals.All()
	// Cleanup runs after all parallel subtests, including on a worker failure.
	t.Cleanup(func() {
		if got := animals.Names(); !slices.Equal(got, baseline) {
			t.Error("concurrent calls changed the animal list")
		}
	})
	for worker := range 8 {
		t.Run(strconv.Itoa(worker), func(t *testing.T) {
			t.Parallel()
			for range 32 {
				if animals.Count() != len(baseline) {
					t.Fatal("Count changed during concurrent calls")
				}
				if got := slices.Collect(sequence); !slices.Equal(got, baseline) {
					t.Fatal("shared iterator did not yield the sorted list")
				}
				for _, name := range baseline {
					if !animals.Contains(name) {
						t.Fatalf("Contains(%q) returned false", name)
					}
				}
				if got := animals.Random(); !slices.Contains(baseline, got) {
					t.Fatalf("Random returned unknown animal %q", got)
				}
				names := animals.Names()
				if !slices.Equal(names, baseline) {
					t.Fatal("Names changed during concurrent calls")
				}
				matches := animals.StartingWith("cat")
				if !slices.Equal(matches, cats) {
					t.Fatalf("StartingWith(cat) = %v, want %v", matches, cats)
				}
				sample := animals.RandomN(len(baseline))
				// Sorting checks membership and uniqueness without assuming a
				// particular random order or making probabilistic assertions.
				slices.Sort(sample)
				if !slices.Equal(sample, baseline) {
					t.Fatal("full sample is not a permutation of Names")
				}
				for _, owned := range [][]string{names, matches, sample} {
					for index := range owned {
						owned[index] = "caller mutation"
					}
				}
			}
		})
	}
}
