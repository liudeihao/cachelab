package workload

import "fmt"

// Kind selects how keys are drawn over the key space.
type Kind string

const (
	Uniform Kind = "uniform"
	Zipf    Kind = "zipf"
	Burst   Kind = "burst"
)

// Config controls synthetic workloads. All integer keys live in [0, KeySpace).
type Config struct {
	Kind    Kind
	KeySpace int64
	Ops     int64
	Seed    int64

	// ZipfS is the skew exponent s where probability ∝ 1/rank^s (rank starts at 1).
	// Typical values: 1.001–1.5 (mild) up to ~2 (very hot head).
	ZipfS float64

	// BurstHotFraction is the fraction of KeySpace treated as the "hot" region at the low end.
	BurstHotFraction float64
	// BurstSwitchEvery switches hot/cold phase every N operations.
	BurstSwitchEvery int64
}

func (c Config) Validate() error {
	if c.KeySpace <= 0 {
		return fmt.Errorf("workload: KeySpace must be > 0")
	}
	if c.Ops <= 0 {
		return fmt.Errorf("workload: Ops must be > 0")
	}
	switch c.Kind {
	case Uniform, Zipf, Burst:
	default:
		return fmt.Errorf("workload: unknown Kind %q", c.Kind)
	}
	if c.Kind == Zipf && c.ZipfS <= 1 {
		return fmt.Errorf("workload: ZipfS must be > 1 for finite normalization")
	}
	if c.Kind == Burst {
		if c.BurstHotFraction <= 0 || c.BurstHotFraction >= 1 {
			return fmt.Errorf("workload: BurstHotFraction must be in (0,1)")
		}
		if c.BurstSwitchEvery <= 0 {
			return fmt.Errorf("workload: BurstSwitchEvery must be > 0")
		}
	}
	return nil
}
