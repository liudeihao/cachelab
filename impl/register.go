package impl

import (
	"github.com/cachespec/cachelab/bench"
	"github.com/cachespec/cachelab/cache"
)

func init() {
	bench.RegisterIntCache("lru", func(capacity int, _ int64) cache.Cache[int64, struct{}] {
		return NewLRU(capacity)
	})
	bench.RegisterIntCache("random", func(capacity int, seed int64) cache.Cache[int64, struct{}] {
		return NewRandomEvictSeeded(capacity, seed)
	})
}
