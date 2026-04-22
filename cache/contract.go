package cache

// Cache is the minimal contract exercised by the benchmark driver.
// Capacity is enforced by the implementation constructor; this interface
// intentionally stays small so custom caches stay easy to plug in.
type Cache[K comparable, V any] interface {
	Get(k K) (v V, ok bool)
	Set(k K, v V)
}
