package bench

import (
	"fmt"
	"sync"

	"github.com/cachespec/cachelab/cache"
)

// IntCacheProvider 按容量与负载种子构造 cache.Cache[int64, struct{}]。
// seed 来自 workload.Config.Seed；不需要种子的实现可忽略第二个参数。
type IntCacheProvider func(capacity int, seed int64) cache.Cache[int64, struct{}]

var (
	regMu        sync.RWMutex
	intProviders = map[string]IntCacheProvider{}
)

// RegisterIntCache 按名称注册内置或可插拔实现，供 CLI 与工具链按名查找。
// 同一 name 重复注册会 panic（通常在 init 阶段暴露配置错误）。
func RegisterIntCache(name string, p IntCacheProvider) {
	regMu.Lock()
	defer regMu.Unlock()
	if p == nil {
		panic("bench: RegisterIntCache: provider 不能为 nil")
	}
	if _, exists := intProviders[name]; exists {
		panic(fmt.Sprintf("bench: RegisterIntCache: 重复注册 %q", name))
	}
	intProviders[name] = p
}

// IntCacheProviderByName 返回已注册的构造器；未找到则返回错误。
func IntCacheProviderByName(name string) (IntCacheProvider, error) {
	regMu.RLock()
	defer regMu.RUnlock()
	p, ok := intProviders[name]
	if !ok {
		return nil, fmt.Errorf("bench: 未知的缓存名 %q（尚未 RegisterIntCache）", name)
	}
	return p, nil
}
