# cachelab

这是一个 **playground（实验场）**：开发者在本仓库里**实现自己的缓存**，用统一的负载与指标**验证想法**（命中率、吞吐、不同淘汰策略对比等）。代码按包划分（`cache` / `workload` / `bench`…）只是为了结构清晰，**并不要求**你把本项目当成对外发布的 Go 库来依赖；默认用法就是：**克隆 → 在 `playground/` 里写代码 → 跑 `cmd/cachelab` 或批量实验**。

**仓库自带的教学对照实现**在 **`examples/`**（包名 `examples`）。`cmd/cachelab` 在启动时调用 **`examples.RegisterAll()`**，注册名：`lru`、`fifo`、`clock`、`random`，方便你对照学习，**不是你的作业区**。

默认按 **GOMAXPROCS 路数的 goroutine** 对**同一缓存实例**并发 `Get`/`Set`；若要与单线程轨迹逐位对齐，请使用 **`-workers 1`**。

## 快速开始

```bash
go run ./cmd/cachelab -workload zipf -cache lru
go run ./cmd/cachelab -workload zipf -cache fifo -json
go run ./cmd/cachelab -workers 1 -workload zipf -cache clock
go run ./cmd/cachelab -read 0 -workload uniform -cache lru
```

选项说明：`go run ./cmd/cachelab -h`。

## 我的缓存写在哪？（本仓库内）

1. 在 **`playground/` 下新建子目录**，例如 `playground/mylru`，包名自定（如 `package mylru`）。
2. 实现 `cache.Cache[int64, struct{}]`，并提供 **`Register()`**（或同名显式函数），在函数体内调用 `bench.RegisterIntCache("mylru", provider)`。
3. 打开 **`cmd/cachelab/main.go`**：先 `import "…/playground/mylru"`，在 **`examples.RegisterAll()` 之后**调用 **`mylru.Register()`**（与内置示例同一套「显式注册」约定）。
4. 运行：`go run ./cmd/cachelab -cache mylru -workload zipf`。

仓库已在 **`playground/directmap`** 提供一个示例（直接映射缓存），并在 `cmd/cachelab/main.go` 里调用了 `directmap.Register()`，可直接：`go run ./cmd/cachelab -cache directmap -workload zipf`。

不想走 CLI 时，也可以在任意 `main` 或测试里直接构造 `bench.IntCacheProvider` 调用 `bench.Run`（见下文）。

## 批量实验（固化跑批）

1. 编辑 **`experiments/default.json`**：每项 `name` + `args`（建议带 `-json`）。
2. 在仓库根目录：

```bash
make experiments

# 无 make 时
go build -o bin/cachelab.exe ./cmd/cachelab
go run ./cmd/expbatch -bin bin/cachelab.exe -config experiments/default.json -out results
```

每条实验输出 `results/<name>.json`，汇总见 **`results/summary.json`**。`expbatch`：`go run ./cmd/expbatch -h`。

Windows 上若 `go build -o bin/cachelab` 得到无 `.exe` 后缀的文件，`expbatch` 可能回退为 `go run ./cmd/cachelab`；推荐用 **`bin/cachelab.exe`**（见 `Makefile`）。

## 接口与编程式调用

实现 `cache.Cache[int64, struct{}]`（`Get`/`Set` **须并发安全**），再交给 `bench.Run`：

```go
type Cache[K comparable, V any] interface {
	Get(k K) (v V, ok bool)
	Set(k K, v V)
}
```

```go
provider := func(capacity int, seed int64) cache.Cache[int64, struct{}] {
	return NewMyCache(capacity, seed)
}
res, err := bench.Run(wcfg, rcfg, provider)
```

### 按名注册（给 `-cache` 用）

推荐 **显式调用**（init 副作用不易读、也难控制顺序）：

- 内置示例：`examples.RegisterAll()`（在 `cmd/cachelab/main.go` 开头已调用）。
- 你的实现：在子包写 `Register()`，在 `main` 里 `examples.RegisterAll()` 之后调用 `yours.Register()`。

每个进程内 **`RegisterIntCache` 对同名只能注册一次**（重复会 panic）。

## 目录说明

- `cache/` — 接口契约
- `workload/` — 合成负载
- `bench/` — 驱动、指标、`RegisterIntCache`
- `examples/` — 仓库维护的对照实现（勿混入个人实验）
- `playground/` — **你的实验代码**（子包 + 注册；内含示例 `directmap`）
- `cmd/cachelab` — 命令行
- `cmd/expbatch` — 批量跑配置
- `experiments/` — 实验列表 JSON

## 行为说明

- **Zipf** 会按 `keyspace` 建累积分布表；键空间极大时内存占用高。
- **命中率**只统计正式测量阶段的 Get；预热单独报告。**`read=0`** 为纯写，测量阶段无 Get 时命中率为 0。
- **Workers**：`0` → `GOMAXPROCS`；`1` → 单 goroutine 严格序列；`>1` → 多 worker 共享缓存、独立随机流，命中率一般不再与 `-workers 1` 逐位相同。Burst 在并发下按各 worker 本地序号切换相位。

## 设计取舍

- **锁与并发**：`examples` 里多为单锁实现；大 `workers` 时吞吐常受锁争用限制。要验证「高并发结构」可自己在 `playground` 里做分片等变体。
- **值类型 `struct{}`**：当前按**条目数**定容；若要按字节或代价建模，可在 playground 里扩展自己的类型与驱动适配层。

## go.mod

`go.mod` 里的 module 路径用于**本仓库内部 import**；仅在本机或团队内当 playground 用时，不必关心「对外发布」。
