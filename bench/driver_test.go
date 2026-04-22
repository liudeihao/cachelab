package bench

import (
	"runtime"
	"testing"

	"github.com/cachespec/cachelab/cache"
	"github.com/cachespec/cachelab/impl"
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
	rcfg := RunConfig{
		Capacity:  256,
		WarmupOps: 30_000,
		ReadRatio: 0.9,
		Workers:   1,
	}

	lruRes, err := Run(wcfg, rcfg, func(capacity int) cache.Cache[int64, struct{}] {
		return impl.NewLRU(capacity)
	})
	if err != nil {
		t.Fatal(err)
	}
	rndRes, err := Run(wcfg, rcfg, func(capacity int) cache.Cache[int64, struct{}] {
		return impl.NewRandomEvictSeeded(capacity, wcfg.Seed)
	})
	if err != nil {
		t.Fatal(err)
	}

	if lruRes.HitRate <= rndRes.HitRate {
		t.Fatalf("Zipf 下单线程期望 LRU 命中率高于 random；得到 lru=%v random=%v", lruRes.HitRate, rndRes.HitRate)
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
	rcfg := RunConfig{
		Capacity:  64,
		WarmupOps: 10_000,
		ReadRatio: 0.8,
		Workers:   n,
	}
	_, err := Run(wcfg, rcfg, func(capacity int) cache.Cache[int64, struct{}] {
		return impl.NewLRU(capacity)
	})
	if err != nil {
		t.Fatal(err)
	}
}
