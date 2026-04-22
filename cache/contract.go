package cache

// Cache 是驱动程序会调用的最小契约。
// 容量由实现方在构造函数里固定；接口刻意保持精简，便于接入自定义实现。
//
// 约定：实现必须对 Get / Set 并发安全，除非文档明确声明仅支持单线程。
type Cache[K comparable, V any] interface {
	Get(k K) (v V, ok bool)
	Set(k K, v V)
}
