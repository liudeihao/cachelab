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
		wlKind   = flag.String("workload", "zipf", "uniform | zipf | burst")
		keySpace = flag.Int64("keyspace", 10_000, "key universe size [0,keyspace)")
		ops      = flag.Int64("ops", 500_000, "measured operations after warmup")
		capacity = flag.Int("capacity", 512, "cache capacity (max entries)")
		seed     = flag.Int64("seed", 42, "RNG seed for workload (and random eviction cache)")
		warmup   = flag.Int64("warmup", 50_000, "warmup operations (not in hit-rate denominator)")
		readPct  = flag.Float64("read", 80, "percent of ops that are Gets (0-100]")
		zipfS    = flag.Float64("zipf-s", 0, "Zipf exponent s; 0 means default 1.2")
		burstHot = flag.Float64("burst-hot", 0.25, "burst: fraction of keyspace that is hot")
		burstSw  = flag.Int64("burst-switch", 10_000, "burst: switch hot/cold every N ops")
		cacheID  = flag.String("cache", "lru", "lru | random")
		jsonOut  = flag.Bool("json", false, "print JSON instead of text table")
	)
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: cachelab [flags]\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	readRatio := *readPct / 100.0
	if readRatio <= 0 || readRatio > 1 {
		fmt.Fprintln(os.Stderr, "read must be in (0,100]")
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
		return nil, fmt.Errorf("unknown -cache %q (try lru or random)", name)
	}
}
