package workload

import "fmt"

// Kind 表示在键空间上如何抽样访问键。
type Kind string

const (
	Uniform Kind = "uniform"
	Zipf    Kind = "zipf"
	Burst   Kind = "burst"
)

// Config 控制合成负载。所有整型键落在 [0, KeySpace)。
type Config struct {
	Kind     Kind
	KeySpace int64
	Ops      int64
	Seed     int64

	// ZipfS 为 Zipf 倾斜指数 s，概率质量 ∝ 1/rank^s（rank 从 1 起）。
	// 常见取值：约 1.001–1.5（温和）到约 2（头部极热）。
	ZipfS float64

	// BurstHotFraction：键空间低端被视为「热区」的比例。
	BurstHotFraction float64
	// BurstSwitchEvery：每经过 N 次访问在热/冷相位之间切换。
	BurstSwitchEvery int64
}

func (c Config) Validate() error {
	if c.KeySpace <= 0 {
		return fmt.Errorf("workload: KeySpace 必须大于 0")
	}
	if c.Ops <= 0 {
		return fmt.Errorf("workload: Ops 必须大于 0")
	}
	switch c.Kind {
	case Uniform, Zipf, Burst:
	default:
		return fmt.Errorf("workload: 未知的 Kind %q", c.Kind)
	}
	if c.Kind == Zipf && c.ZipfS <= 1 {
		return fmt.Errorf("workload: ZipfS 必须大于 1（归一化才有限）")
	}
	if c.Kind == Burst {
		if c.BurstHotFraction <= 0 || c.BurstHotFraction >= 1 {
			return fmt.Errorf("workload: BurstHotFraction 必须在 (0,1) 内")
		}
		if c.BurstSwitchEvery <= 0 {
			return fmt.Errorf("workload: BurstSwitchEvery 必须大于 0")
		}
	}
	return nil
}
