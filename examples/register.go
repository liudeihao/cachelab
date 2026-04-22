package examples

import (
	"github.com/cachespec/cachelab/bench"
	"github.com/cachespec/cachelab/cache"
)

// RegisterAll 将本包内置的示例缓存注册到 bench（lru、random、fifo、clock）。
// 应在进程内显式调用一次（例如 cmd/cachelab 的 main 开头）；重复调用会因重名而 panic。
func RegisterAll() {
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
