package workload

import (
	"math"
	"math/rand"
	"sort"
)

// makeZipfKey returns a function that samples keys in [0, n) with
// probability mass ∝ 1/(rank+1)^s where rank is the key index (hotter = smaller key).
func makeZipfKey(rng *rand.Rand, n int64, s float64) func() int64 {
	if n <= 0 {
		panic("makeZipfKey: n <= 0")
	}
	if s <= 1 {
		panic("makeZipfKey: s must be > 1")
	}
	weights := make([]float64, n)
	sum := 0.0
	for i := int64(0); i < n; i++ {
		w := 1.0 / math.Pow(float64(i+1), s)
		weights[i] = w
		sum += w
	}
	cum := make([]float64, n)
	c := 0.0
	for i := int64(0); i < n; i++ {
		c += weights[i] / sum
		cum[i] = c
	}
	// Fix last bucket to 1.0 for binary search stability.
	cum[n-1] = 1

	return func() int64 {
		u := rng.Float64()
		// Find first i with cum[i] >= u
		idx := sort.Search(len(cum), func(i int) bool { return cum[i] >= u })
		if idx >= len(cum) {
			return n - 1
		}
		return int64(idx)
	}
}
