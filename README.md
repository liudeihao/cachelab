# cachelab

Small, self-contained toolkit to **benchmark your own in-memory cache** behind a tiny Go interface, using **synthetic workloads** (uniform, Zipf, burst). Ships with **reference implementations** (LRU, random eviction) for comparison and learning.

## Quick start

```bash
go run ./cmd/cachelab -workload zipf -cache lru
go run ./cmd/cachelab -workload zipf -cache random -json
```

Flags: see `cachelab -h`.

## Plug in your cache

Implement `cache.Cache[int64, struct{}]`:

```go
type Cache[K comparable, V any] interface {
	Get(k K) (v V, ok bool)
	Set(k K, v V)
}
```

Then pass a factory to `bench.Run`:

```go
factory := func(capacity int) cache.Cache[int64, struct{}] { return mypkg.NewMyCache(capacity) }
res, err := bench.Run(wcfg, rcfg, factory)
```

## Layout

- `cache/` — interface contract
- `workload/` — reproducible key streams
- `bench/` — driver, metrics, JSON/text output
- `impl/` — teaching baselines (LRU, random eviction)
- `cmd/cachelab` — CLI

## Notes

- Zipf sampling precomputes a cumulative table of size `keyspace`; very large key spaces cost memory.
- Hit rate is measured on **Gets in the measured phase** only; warmup is reported separately.
