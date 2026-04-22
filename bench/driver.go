package bench

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cachespec/cachelab/cache"
	"github.com/cachespec/cachelab/workload"
)

// RunConfig 控制驱动如何执行负载。
type RunConfig struct {
	Capacity  int
	WarmupOps int64
	ReadRatio float64

	// Workers 为并发度：
	//   0 — 使用 runtime.GOMAXPROCS(0)（默认，面向多核争用）；
	//   1 — 单 goroutine 严格按序列回放负载（命中率与单线程轨迹一致、可复现）；
	//  >1 — 固定 goroutine 数，共享同一缓存实例，每 worker 独立 RNG 流（见 Run 注释）。
	Workers int
}

// Validate 校验 RunConfig。
func (c RunConfig) Validate() error {
	if c.Capacity <= 0 {
		return fmt.Errorf("bench: Capacity 必须大于 0")
	}
	if c.WarmupOps < 0 {
		return fmt.Errorf("bench: WarmupOps 必须大于等于 0")
	}
	if c.ReadRatio <= 0 || c.ReadRatio > 1 {
		return fmt.Errorf("bench: ReadRatio 须在 (0,1] 内")
	}
	return nil
}

// IntCacheFactory 按给定容量构造 cache.Cache[int64, struct{}]。
type IntCacheFactory func(capacity int) cache.Cache[int64, struct{}]

// Run 将负载施加到缓存并返回统计。
//
// 并发语义：
//   - Workers==1：全局单一操作序列，严格顺序执行，命中率可完全复现。
//   - Workers>1：多个 goroutine 共享同一缓存；每个 worker 使用派生 Seed 的独立 Generator，
//     预热与测量的操作数按 worker 均分（余数摊到前几个 worker）。此时全局访问交错，
//     命中率是「争用 + 多流 Zipf」下的统计量，一般不再与单线程序列逐位等价。
//     Burst 模式下相位以各 worker 本地序计数，而非全局一条时间线。
func Run(wcfg workload.Config, rcfg RunConfig, factory IntCacheFactory) (Result, error) {
	if err := rcfg.Validate(); err != nil {
		return Result{}, err
	}
	workers := normalizeWorkers(rcfg.Workers)
	if workers == 1 {
		return runSequential(wcfg, rcfg, factory)
	}
	return runConcurrent(wcfg, rcfg, factory, workers)
}

func normalizeWorkers(w int) int {
	if w == 0 {
		w = runtime.GOMAXPROCS(0)
		if w < 1 {
			w = 1
		}
	}
	if w < 1 {
		w = 1
	}
	return w
}

func workerSeed(base int64, workerID int) int64 {
	return base + int64(workerID+1)*1_000_003
}

func splitTotal(total int64, parts int) []int64 {
	if parts < 1 {
		parts = 1
	}
	out := make([]int64, parts)
	if total == 0 {
		return out
	}
	b := total / int64(parts)
	r := total % int64(parts)
	for i := 0; i < parts; i++ {
		out[i] = b
		if int64(i) < r {
			out[i]++
		}
	}
	return out
}

func runSequential(wcfg workload.Config, rcfg RunConfig, factory IntCacheFactory) (Result, error) {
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

	return finalizeResult(1, rcfg.WarmupOps, wcfg.Ops, wh, wm, h, m, gets, sets, elapsed), nil
}

func runConcurrent(wcfg workload.Config, rcfg RunConfig, factory IntCacheFactory, workers int) (Result, error) {
	c := factory(rcfg.Capacity)
	gens := make([]*workload.Generator, workers)
	for w := 0; w < workers; w++ {
		wc := wcfg
		wc.Seed = workerSeed(wcfg.Seed, w)
		g, err := workload.NewGenerator(wc, rcfg.ReadRatio)
		if err != nil {
			return Result{}, err
		}
		gens[w] = g
	}

	warmParts := splitTotal(rcfg.WarmupOps, workers)
	measParts := splitTotal(wcfg.Ops, workers)

	var wh, wm atomic.Int64

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		wid := w
		go func() {
			defer wg.Done()
			gen := gens[wid]
			nw := warmParts[wid]
			for i := int64(0); i < nw; i++ {
				op := gen.Next(i)
				switch op.Kind {
				case workload.OpGet:
					_, ok := c.Get(op.Key)
					if ok {
						wh.Add(1)
					} else {
						wm.Add(1)
					}
				case workload.OpSet:
					c.Set(op.Key, struct{}{})
				}
			}
		}()
	}
	wg.Wait()

	var h, m, gets, sets atomic.Int64
	start := time.Now()
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		wid := w
		go func() {
			defer wg.Done()
			gen := gens[wid]
			nw := warmParts[wid]
			nm := measParts[wid]
			for i := int64(0); i < nm; i++ {
				op := gen.Next(nw + i)
				switch op.Kind {
				case workload.OpGet:
					gets.Add(1)
					_, ok := c.Get(op.Key)
					if ok {
						h.Add(1)
					} else {
						m.Add(1)
					}
				case workload.OpSet:
					sets.Add(1)
					c.Set(op.Key, struct{}{})
				}
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	return finalizeResult(workers, rcfg.WarmupOps, wcfg.Ops, wh.Load(), wm.Load(), h.Load(), m.Load(), gets.Load(), sets.Load(), elapsed), nil
}

func finalizeResult(workers int, warmupOps, measuredOps, wh, wm, h, m, gets, sets int64, elapsed time.Duration) Result {
	denom := h + m
	hitRate := 0.0
	missRate := 0.0
	if denom > 0 {
		hitRate = float64(h) / float64(denom)
		missRate = float64(m) / float64(denom)
	}

	opsSec := float64(measuredOps) / elapsed.Seconds()
	avgNs := float64(elapsed.Nanoseconds()) / float64(measuredOps)
	if measuredOps == 0 {
		opsSec = 0
		avgNs = 0
	}

	return Result{
		Workers:       workers,
		WarmupOps:     warmupOps,
		MeasuredOps:   measuredOps,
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
	}
}
