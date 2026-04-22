package workload

import (
	"fmt"
	"math/rand"
)

// OpKind is either a read-like Get or a write-like Set.
type OpKind int

const (
	OpGet OpKind = iota
	OpSet
)

// Op is one cache access the driver will apply.
type Op struct {
	Kind OpKind
	Key  int64
}

// Generator yields a reproducible stream of Ops from Config.
type Generator struct {
	cfg       Config
	rng       *rand.Rand
	nextKey   func() int64
	opIdx     int64
	readRatio float64
}

// NewGenerator builds a generator. readRatio is the probability each op is a Get in (0,1].
func NewGenerator(cfg Config, readRatio float64) (*Generator, error) {
	cc := cfg
	if cc.Kind == Zipf && cc.ZipfS == 0 {
		cc.ZipfS = 1.2
	}
	if err := cc.Validate(); err != nil {
		return nil, err
	}
	if readRatio <= 0 || readRatio > 1 {
		return nil, fmt.Errorf("workload: readRatio must be in (0,1], got %v", readRatio)
	}
	rng := rand.New(rand.NewSource(cc.Seed))
	g := &Generator{cfg: cc, rng: rng, readRatio: readRatio}

	switch cc.Kind {
	case Uniform:
		g.nextKey = func() int64 { return rng.Int63n(cc.KeySpace) }
	case Zipf:
		g.nextKey = makeZipfKey(rng, cc.KeySpace, cc.ZipfS)
	case Burst:
		hotN := int64(float64(cc.KeySpace) * cc.BurstHotFraction)
		if hotN < 1 {
			hotN = 1
		}
		coldLo := hotN
		g.nextKey = func() int64 {
			phase := (g.opIdx / cc.BurstSwitchEvery) % 2
			if phase == 0 {
				return rng.Int63n(hotN)
			}
			span := cc.KeySpace - coldLo
			if span <= 0 {
				return rng.Int63n(cc.KeySpace)
			}
			return coldLo + rng.Int63n(span)
		}
	default:
		return nil, fmt.Errorf("workload: unsupported Kind %q", cc.Kind)
	}

	return g, nil
}

// Next returns the op at sequence index i (0-based). The driver calls this in order.
func (g *Generator) Next(i int64) Op {
	g.opIdx = i
	k := g.nextKey()
	kind := OpSet
	if g.rng.Float64() < g.readRatio {
		kind = OpGet
	}
	return Op{Kind: kind, Key: k}
}
