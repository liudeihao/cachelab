package bench

import (
	"fmt"
	"time"

	"github.com/cachespec/cachelab/cache"
	"github.com/cachespec/cachelab/workload"
)

// RunConfig controls how the driver executes a workload.
type RunConfig struct {
	Capacity  int
	WarmupOps int64
	ReadRatio float64
}

// Validate checks RunConfig.
func (c RunConfig) Validate() error {
	if c.Capacity <= 0 {
		return fmt.Errorf("bench: Capacity must be > 0")
	}
	if c.WarmupOps < 0 {
		return fmt.Errorf("bench: WarmupOps must be >= 0")
	}
	if c.ReadRatio <= 0 || c.ReadRatio > 1 {
		return fmt.Errorf("bench: ReadRatio must be in (0,1]")
	}
	return nil
}

// IntCacheFactory builds a cache.Cache[int64, struct{}] with the given capacity.
type IntCacheFactory func(capacity int) cache.Cache[int64, struct{}]

// Run drives workload ops through the cache and returns measured stats.
// Hit rate is computed over measured Gets only (Sets do not affect hit rate).
func Run(wcfg workload.Config, rcfg RunConfig, factory IntCacheFactory) (Result, error) {
	if err := rcfg.Validate(); err != nil {
		return Result{}, err
	}
	gen, err := workload.NewGenerator(wcfg, rcfg.ReadRatio)
	if err != nil {
		return Result{}, err
	}

	c := factory(rcfg.Capacity)

	var wh, wm int64
	var h, m int64
	var gets, sets int64

	apply := func(i int64, warmup bool) {
		op := gen.Next(i)
		switch op.Kind {
		case workload.OpGet:
			_, ok := c.Get(op.Key)
			if warmup {
				if ok {
					wh++
				} else {
					wm++
				}
			} else {
				gets++
				if ok {
					h++
				} else {
					m++
				}
			}
		case workload.OpSet:
			if !warmup {
				sets++
			}
			c.Set(op.Key, struct{}{})
		}
	}

	var i int64
	for i = 0; i < rcfg.WarmupOps; i++ {
		apply(i, true)
	}

	start := time.Now()
	var j int64
	for j = 0; j < wcfg.Ops; j++ {
		apply(rcfg.WarmupOps+j, false)
	}
	elapsed := time.Since(start)

	denom := h + m
	hitRate := 0.0
	missRate := 0.0
	if denom > 0 {
		hitRate = float64(h) / float64(denom)
		missRate = float64(m) / float64(denom)
	}

	limit := wcfg.Ops
	opsSec := float64(limit) / elapsed.Seconds()
	avgNs := float64(elapsed.Nanoseconds()) / float64(limit)

	return Result{
		WarmupOps:     rcfg.WarmupOps,
		MeasuredOps:   limit,
		WarmupHits:    wh,
		WarmupMisses:  wm,
		Hits:          h,
		Misses:        m,
		Gets:          gets,
		Sets:          sets,
		Duration:      elapsed,
		ThroughputOps: opsSec,
		HitRate:       hitRate,
		MissRate:      missRate,
		AvgNsPerOp:    avgNs,
	}, nil
}
