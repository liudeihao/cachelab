# cachelab

体量很小的 **Go 内存缓存压测与学习** 工具：在统一的 `Cache` 接口后接入**你自己的实现**，用 **uniform / Zipf / burst** 等合成负载观察命中率、吞吐与延迟。

**本仓库自带的教学示例**在目录 **`examples/`**（包名 `examples`），并在 `init` 中注册了：`lru`、`fifo`、`clock`（CLOCK 二次机会）、`random`（随机淘汰）。

默认按 **GOMAXPROCS 路数的 goroutine** 对**同一缓存实例**并发 `Get`/`Set`，以覆盖多核争用；若需要与论文或单线程轨迹逐位对齐，请使用 **`-workers 1`**。

## 快速开始

```bash
go run ./cmd/cachelab -workload zipf -cache lru
go run ./cmd/cachelab -workload zipf -cache fifo -json
# 单 goroutine、严格顺序回放（命中率可复现）
go run ./cmd/cachelab -workers 1 -workload zipf -cache clock
# 纯写（read=0）
go run ./cmd/cachelab -read 0 -workload uniform -cache lru
```

选项说明见：`go run ./cmd/cachelab -h`。

## 用户自己的实现应该写在哪？

**不要**混进 `examples/`：`examples/` 只放本仓库维护的**官方示例**，方便读者对照与跑批。

推荐做法：

1. **独立模块（最常见）**  
   在你自己的仓库/目录里建包，例如 `github.com/you/mycache`，实现 `cache.Cache[int64, struct{}]`，在包的 `init` 里调用 `bench.RegisterIntCache("mine", provider)`。  
   你的 `main` 或 `cmd/cachelab` 的定制入口里：  
   `import _ "github.com/you/mycache"`  
   然后 `-cache mine` 即可。

2. **fork 本仓库做实验**  
   在仓库根下新建**你自己的包路径**，例如 `contrib/mycache/`（包名如 `mycache`），同样用 `RegisterIntCache` 注册；在 `cmd/cachelab/main.go` 里增加一行空白导入 `_ "github.com/cachespec/cachelab/contrib/mycache"`（或你把 module 改成自己的前缀后替换 import）。  
   这样与 `examples/` 在目录上分离，语义清晰。

作为库使用时，也可以**不注册**，直接构造 `bench.IntCacheProvider` 传给 `bench.Run`（见下节）。

## 批量实验（固化跑批）

1. 编辑 **`experiments/default.json`**：每项 `name` + `args`（`args` 会原样传给 `cachelab`，建议带 `-json`）。
2. 在仓库根目录：

```bash
# 有 GNU Make（如 Git Bash）：
make experiments

# 无 make：先编译再跑批（Windows 推荐显式 .exe）
go build -o bin/cachelab.exe ./cmd/cachelab
go run ./cmd/expbatch -bin bin/cachelab.exe -config experiments/default.json -out results
```

结果：每条实验一个 `results/<name>.json`，汇总 **`results/summary.json`**。`expbatch` 说明见 `go run ./cmd/expbatch -h`。

说明：在部分 Windows 环境下，`go build -o bin/cachelab` 可能生成**无 `.exe` 后缀**的可执行文件；`expbatch` 会回退为 **`go run ./cmd/cachelab`**（较慢但可用）。推荐 Makefile 在 Windows 上使用 **`bin/cachelab.exe`**（见仓库 `Makefile`）。

## 接入你的缓存（API）

实现 `cache.Cache[int64, struct{}]`（`Get`/`Set` **须并发安全**），实现 `bench.IntCacheProvider` 并交给 `bench.Run`：

```go
type Cache[K comparable, V any] interface {
	Get(k K) (v V, ok bool)
	Set(k K, v V)
}
```

```go
provider := func(capacity int, seed int64) cache.Cache[int64, struct{}] {
	return mypkg.NewMyCache(capacity, seed)
}
res, err := bench.Run(wcfg, rcfg, provider)
```

### 按名注册（类似 database/sql）

在包的 `init` 中调用 `bench.RegisterIntCache("名称", provider)`，主程序侧对该包**空白导入**即可参与注册，例如（加载本仓库自带示例）：

```go
import _ "github.com/cachespec/cachelab/examples"
p, err := bench.IntCacheProviderByName("lru")
```

你自己的实现放在**你的包**里注册即可，**不必**修改 `cmd/cachelab` 的 switch（已无 switch，全靠注册表）。

## 目录说明

- `cache/` — 接口契约
- `workload/` — 可复现的键/操作流
- `bench/` — 驱动、指标、注册表（顺序 / 并发两种模式）
- `examples/` — **本仓库提供的**教学向参考实现（非用户作业区）
- `cmd/cachelab` — 命令行
- `cmd/expbatch` — 批量跑配置
- `experiments/` — 默认实验列表 JSON

## 行为说明

- **Zipf** 会按 `keyspace` 建一张累积分布表；键空间极大时内存占用明显，适合中小规模实验。
- **命中率**只统计**正式测量阶段**的 Get；预热单独给出计数。**`read=0`** 时为纯写负载，测量阶段无 Get，命中率分母为 0 时命中率为 0。
- **Workers**：`0` → `runtime.GOMAXPROCS(0)`；`1` → 单 goroutine 全局一条操作序列；`>1` → 多 worker 共享缓存，每 worker 使用派生 `Seed` 的独立随机流，全局访问交错，命中率一般不再与 `-workers 1` 逐位相同。Burst 在并发模式下按**各 worker 本地序号**切换相位。

## 设计取舍（并发、值类型、吞吐）

- **并发与锁**：参考实现普遍使用**单把互斥锁**保护结构，在 `workers` 较大时，QPS 往往受**锁争用**限制多于算法本身。若主要想对比「高并发吞吐」，可另实现**分片（sharding）**或细粒度锁的变体，并通过同一 `IntCacheProvider` 注入。
- **值类型 `struct{}`**：当前框架以**条目数（定容条数）**建模驱逐，与 `Cache[int64, struct{}]` 对应；若需模拟 **按字节预算**、不等大 value、代价敏感淘汰，可扩展为带权 value 或单独一层「逻辑字节」接口，属于后续增强方向。

## 模块路径

`go.mod` 中为 `github.com/cachespec/cachelab`，发布时可改为你自己的 module 路径并替换 import。
