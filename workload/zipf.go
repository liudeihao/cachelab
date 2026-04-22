package workload

import (
	"math"
	"math/rand"
	"sort"
)

// makeZipfKey 返回在 [0, n) 上按概率质量 ∝ 1/(rank+1)^s 抽样的函数（rank 即键下标，越小越热）。
func makeZipfKey(rng *rand.Rand, n int64, s float64) func() int64 {
	if n <= 0 {
		panic("makeZipfKey: n <= 0")
	}
	if s <= 1 {
		panic("makeZipfKey: s 必须大于 1")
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
	// 末桶钳到 1.0，便于二分边界稳定。
	cum[n-1] = 1

	return func() int64 {
		u := rng.Float64()
		idx := sort.Search(len(cum), func(i int) bool { return cum[i] >= u })
		if idx >= len(cum) {
			return n - 1
		}
		return int64(idx)
	}
}
