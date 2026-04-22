package bench_test

import (
	"runtime"
	"testing"

	"github.com/cachespec/cachelab/bench"
	"github.com/cachespec/cachelab/cache"
	"github.com/cachespec/cachelab/examples"
	"github.com/cachespec/cachelab/workload"
)

func TestRunZipfLRUBetterThanRandom(t *testing.T) {
	wcfg := workload.Config{
		Kind:     workload.Zipf,
		KeySpace: 5_000,
		Ops:      200_000,
		Seed:     7,
		ZipfS:    1.3,
	}
	rcfg := bench.RunConfig{
		Capacity:  256,
		WarmupOps: 30_000,
		ReadRatio: 0.9,
		Workers:   1,
	}

	lruRes, err := bench.Run(wcfg, rcfg, func(capacity int, seed int64) cache.Cache[int64, struct{}] {
		return examples.NewLRU(capacity)
	})
	if err != nil {
		t.Fatal(err)
	}
	rndRes, err := bench.Run(wcfg, rcfg, func(capacity int, seed int64) cache.Cache[int64, struct{}] {
		return examples.NewRandomEvictSeeded(capacity, seed)
	})
	if err != nil {
		t.Fatal(err)
	}

	if lruRes.HitRate <= rndRes.HitRate {
		t.Fatalf("Zipf 下单线程期望 LRU 命中率高于 random；得到 lru=%v random=%v", lruRes.HitRate, rndRes.HitRate)
	}
}

func TestRunWriteOnlyNoGets(t *testing.T) {
	wcfg := workload.Config{
		Kind:     workload.Uniform,
		KeySpace: 100,
		Ops:      10_000,
		Seed:     1,
	}
	rcfg := bench.RunConfig{
		Capacity:  10,
		WarmupOps: 1_000,
		ReadRatio: 0,
		Workers:   1,
	}
	res, err := bench.Run(wcfg, rcfg, func(capacity int, _ int64) cache.Cache[int64, struct{}] {
		return examples.NewLRU(capacity)
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Gets != 0 {
		t.Fatalf("纯写负载应无 Get，得到 gets=%d", res.Gets)
	}
	if res.Sets != wcfg.Ops {
		t.Fatalf("测量阶段 Set 数应等于 ops，得到 sets=%d ops=%d", res.Sets, wcfg.Ops)
	}
}

func TestRunConcurrentNoPanic(t *testing.T) {
	n := runtime.GOMAXPROCS(0)
	if n < 2 {
		n = 2
	}
	wcfg := workload.Config{
		Kind:     workload.Uniform,
		KeySpace: 1_000,
		Ops:      50_000,
		Seed:     1,
	}
	rcfg := bench.RunConfig{
		Capacity:  64,
		WarmupOps: 10_000,
		ReadRatio: 0.8,
		Workers:   n,
	}
	_, err := bench.Run(wcfg, rcfg, func(capacity int, _ int64) cache.Cache[int64, struct{}] {
		return examples.NewLRU(capacity)
	})
	if err != nil {
		t.Fatal(err)
	}
}
