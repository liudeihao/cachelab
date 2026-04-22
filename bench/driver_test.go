package bench

import (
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
		t.Fatalf("expected LRU hit rate > random on Zipf; got lru=%v random=%v", lruRes.HitRate, rndRes.HitRate)
	}
}
