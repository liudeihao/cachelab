package impl

import (
	"math/rand"
	"sync"

	"github.com/cachespec/cachelab/cache"
)

// RandomEvict keeps a map and evicts a random key when over capacity.
// Useful as a deliberately weak baseline for teaching.
type RandomEvict struct {
	cap int
	mu  sync.Mutex
	rng *rand.Rand
	m   map[int64]struct{}
}

// NewRandomEvictSeeded returns a fixed-capacity cache with RNG-based eviction.
// The same seed makes eviction choices reproducible for a fixed workload.
func NewRandomEvictSeeded(cap int, seed int64) cache.Cache[int64, struct{}] {
	if cap <= 0 {
		cap = 1
	}
	return &RandomEvict{
		cap: cap,
		rng: rand.New(rand.NewSource(seed)),
		m:   make(map[int64]struct{}, cap),
	}
}

func (r *RandomEvict) Get(k int64) (struct{}, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.m[k]
	return struct{}{}, ok
}

func (r *RandomEvict) Set(k int64, _ struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.m[k]; ok {
		return
	}
	if len(r.m) >= r.cap {
		keys := make([]int64, 0, len(r.m))
		for ek := range r.m {
			keys = append(keys, ek)
		}
		victim := keys[r.rng.Intn(len(keys))]
		delete(r.m, victim)
	}
	r.m[k] = struct{}{}
}
