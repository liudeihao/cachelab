package bench

import (
	"encoding/json"
	"fmt"
	"time"
)

// Result 汇总一次运行（含可选预热）后的计数。
type Result struct {
	// Workers 为实际参与测量的 goroutine 数（顺序模式下为 1）。
	Workers int `json:"workers"`

	WarmupOps   int64 `json:"warmupOps"`
	MeasuredOps int64 `json:"measuredOps"`

	WarmupHits   int64 `json:"warmupHits"`
	WarmupMisses int64 `json:"warmupMisses"`

	Hits   int64 `json:"hits"`
	Misses int64 `json:"misses"`
	Gets   int64 `json:"gets"`
	Sets   int64 `json:"sets"`

	Duration       time.Duration `json:"duration"`
	ThroughputOps  float64       `json:"throughputOpsPerSec"`
	HitRate        float64       `json:"hitRate"`
	MissRate       float64       `json:"missRate"`
	AvgNsPerOp     float64       `json:"avgNsPerOp"`
}

// HitRateWarmup 仅统计预热阶段的命中率（观察局部性是否已建立）。
func (r Result) HitRateWarmup() float64 {
	d := r.WarmupHits + r.WarmupMisses
	if d == 0 {
		return 0
	}
	return float64(r.WarmupHits) / float64(d)
}

// StringTable 输出人类可读的汇总（中文）。
func (r Result) StringTable() string {
	return fmt.Sprintf(
		"goroutine 数: %d\n"+
			"测量操作数: %d  耗时: %s  吞吐: %.0f ops/s  平均: %.1f ns/op\n"+
			"Get: %d  Set: %d  命中: %d  未命中: %d  命中率: %.4f\n"+
			"预热: 操作数=%d  预热命中率: %.4f\n",
		r.Workers,
		r.MeasuredOps, r.Duration, r.ThroughputOps, r.AvgNsPerOp,
		r.Gets, r.Sets, r.Hits, r.Misses, r.HitRate,
		r.WarmupOps, r.HitRateWarmup(),
	)
}

// JSON 将 Result 格式化为缩进 JSON。
func (r Result) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}
