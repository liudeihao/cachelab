package directmap

import (
	"github.com/cachespec/cachelab/bench"
	"github.com/cachespec/cachelab/cache"
)

// Register 将本示例注册为 -cache directmap，供 cmd/cachelab 在 main 中显式调用。
func Register() {
	bench.RegisterIntCache("directmap", func(capacity int, _ int64) cache.Cache[int64, struct{}] {
		return New(capacity)
	})
}
