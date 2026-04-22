package examples

import (
	"math/rand"
	"sync"

	"github.com/cachespec/cachelab/cache"
)

// RandomEvict 使用 map 保存条目，超容量时随机驱逐一条。
// 作为刻意偏弱的教学基线，便于与 LRU 等对比。
type RandomEvict struct {
	cap int
	mu  sync.Mutex
	// rng 仅在持有 mu 时使用，并发安全由互斥锁保证。
	rng *rand.Rand
	m   map[int64]struct{}
}

// NewRandomEvictSeeded 返回定容缓存；相同 seed 在单线程、固定交错下驱逐序列可复现。
// 多 goroutine 争用时，实际交错取决于调度，整体行为不再逐位可复现。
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
