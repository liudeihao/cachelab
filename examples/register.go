package examples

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
	bench.RegisterIntCache("fifo", func(capacity int, _ int64) cache.Cache[int64, struct{}] {
		return NewFIFO(capacity)
	})
	bench.RegisterIntCache("clock", func(capacity int, _ int64) cache.Cache[int64, struct{}] {
		return NewClock(capacity)
	})
}
