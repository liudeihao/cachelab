package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/cachespec/cachelab/bench"
	"github.com/cachespec/cachelab/cache"
	"github.com/cachespec/cachelab/impl"
	"github.com/cachespec/cachelab/workload"
)

func main() {
	var (
		wlKind   = flag.String("workload", "zipf", "负载类型：uniform | zipf | burst")
		keySpace = flag.Int64("keyspace", 10_000, "键空间大小，键域为 [0,keyspace)")
		ops      = flag.Int64("ops", 500_000, "预热结束后、正式测量的操作总数")
		capacity = flag.Int("capacity", 512, "缓存容量（最多条目数）")
		seed     = flag.Int64("seed", 42, "负载 RNG 种子；random 淘汰缓存也使用该种子")
		warmup   = flag.Int64("warmup", 50_000, "预热操作数（不计入命中率分母）")
		readPct  = flag.Float64("read", 80, "Get 占比（0-100]，其余为 Set")
		zipfS    = flag.Float64("zipf-s", 0, "Zipf 指数 s；0 表示默认 1.2")
		burstHot = flag.Float64("burst-hot", 0.25, "burst：热区占键空间比例")
		burstSw  = flag.Int64("burst-switch", 10_000, "burst：每 N 次访问切换热/冷相位")
		cacheID  = flag.String("cache", "lru", "内置缓存：lru | random")
		workers  = flag.Int("workers", 0, "并发 goroutine 数；0=GOMAXPROCS；1=单线程严格序列（可复现）")
		jsonOut  = flag.Bool("json", false, "输出 JSON 而非文本表")
	)
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "用法: cachelab [选项]\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	readRatio := *readPct / 100.0
	if readRatio <= 0 || readRatio > 1 {
		fmt.Fprintln(os.Stderr, "read 须在 (0,100] 内")
		os.Exit(2)
	}

	wcfg := workload.Config{
		Kind:             workload.Kind(strings.ToLower(*wlKind)),
		KeySpace:         *keySpace,
		Ops:              *ops,
		Seed:             *seed,
		ZipfS:            *zipfS,
		BurstHotFraction: *burstHot,
		BurstSwitchEvery: *burstSw,
	}
	if wcfg.Kind == workload.Zipf && wcfg.ZipfS == 0 {
		wcfg.ZipfS = 1.2
	}

	rcfg := bench.RunConfig{
		Capacity:  *capacity,
		WarmupOps: *warmup,
		ReadRatio: readRatio,
		Workers:   *workers,
	}

	factory, err := cacheFactory(strings.ToLower(*cacheID), *seed)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	res, err := bench.Run(wcfg, rcfg, factory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if *jsonOut {
		b, err := res.JSON()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(string(b))
		return
	}
	fmt.Print(res.StringTable())
}

func cacheFactory(name string, seed int64) (bench.IntCacheFactory, error) {
	switch name {
	case "lru":
		return func(capacity int) cache.Cache[int64, struct{}] {
			return impl.NewLRU(capacity)
		}, nil
	case "random":
		return func(capacity int) cache.Cache[int64, struct{}] {
			return impl.NewRandomEvictSeeded(capacity, seed)
		}, nil
	default:
		return nil, fmt.Errorf("未知 -cache %q（可用 lru 或 random）", name)
	}
}
