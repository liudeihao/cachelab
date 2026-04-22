# cachelab

体量很小的 **Go 内存缓存压测与学习** 工具：在统一的 `Cache` 接口后接入**你自己的实现**，用 **uniform / Zipf / burst** 等合成负载观察命中率、吞吐与延迟；内置 **LRU**、**随机淘汰** 作为参考实现。

默认按 **`GOMAXPROCS` 路数的 goroutine** 对**同一缓存实例**并发 `Get`/`Set`，以覆盖多核争用；若需要与论文或单线程轨迹逐位对齐，请使用 **`-workers 1`**。

## 快速开始

```bash
go run ./cmd/cachelab -workload zipf -cache lru
go run ./cmd/cachelab -workload zipf -cache random -json
# 单 goroutine、严格顺序回放（命中率可复现）
go run ./cmd/cachelab -workers 1 -workload zipf -cache lru
```

选项说明见：`go run ./cmd/cachelab -h`。

## 接入你的缓存

实现 `cache.Cache[int64, struct{}]`（`Get`/`Set` **须并发安全**），再传入工厂函数：

```go
type Cache[K comparable, V any] interface {
	Get(k K) (v V, ok bool)
	Set(k K, v V)
}
```

```go
factory := func(capacity int) cache.Cache[int64, struct{}] {
	return mypkg.NewMyCache(capacity)
}
res, err := bench.Run(wcfg, rcfg, factory)
```

## 目录说明

- `cache/` — 接口契约
- `workload/` — 可复现的键/操作流
- `bench/` — 驱动与指标（顺序 / 并发两种模式）
- `impl/` — 教学向参考实现
- `cmd/cachelab` — 命令行

## 行为说明

- **Zipf** 会按 `keyspace` 建一张累积分布表；键空间极大时内存占用明显，适合中小规模实验。
- **命中率**只统计**正式测量阶段**的 Get；预热单独给出计数。
- **`Workers`**：`0` → `runtime.GOMAXPROCS(0)`；`1` → 单 goroutine 全局一条操作序列；`>1` → 多 worker 共享缓存，每 worker 使用派生 `Seed` 的独立随机流，全局访问交错，命中率一般不再与 `-workers 1` 逐位相同。**Burst** 在并发模式下按**各 worker 本地序号**切换相位。

## 模块路径

`go.mod` 中为 `github.com/cachespec/cachelab`，发布时可改为你自己的 module 路径并替换 import。
