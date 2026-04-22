package bench

import (
	"encoding/json"
	"fmt"
	"time"
)

// Result aggregates counters for a single run after optional warmup.
type Result struct {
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

// HitRateWarmup reports hit rate during warmup only (for debugging locality onset).
func (r Result) HitRateWarmup() float64 {
	d := r.WarmupHits + r.WarmupMisses
	if d == 0 {
		return 0
	}
	return float64(r.WarmupHits) / float64(d)
}

// StringTable prints a human-readable summary.
func (r Result) StringTable() string {
	return fmt.Sprintf(
		"measured ops: %d  duration: %s  %.0f ops/s  %.1f ns/op\n"+
			"gets: %d  sets: %d  hits: %d  misses: %d  hit rate: %.4f\n"+
			"warmup: ops=%d  hit rate (warmup): %.4f\n",
		r.MeasuredOps, r.Duration, r.ThroughputOps, r.AvgNsPerOp,
		r.Gets, r.Sets, r.Hits, r.Misses, r.HitRate,
		r.WarmupOps, r.HitRateWarmup(),
	)
}

// JSON renders Result as indented JSON.
func (r Result) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}
