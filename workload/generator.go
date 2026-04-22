package workload

import (
	"fmt"
	"math/rand"
)

// OpKind 表示读类 Get 或写类 Set。
type OpKind int

const (
	OpGet OpKind = iota
	OpSet
)

// Op 表示驱动将对缓存执行的一次访问。
type Op struct {
	Kind OpKind
	Key  int64
}

// Generator 根据 Config 产生可复现的 Op 序列。
type Generator struct {
	cfg       Config
	rng       *rand.Rand
	nextKey   func() int64
	opIdx     int64
	readRatio float64
}

// NewGenerator 构造生成器。readRatio 为每次操作是 Get 的概率，范围 [0,1]：
// 0 表示纯写（仅 Set），1 表示纯读（仅 Get），之间为伯努利混合。
func NewGenerator(cfg Config, readRatio float64) (*Generator, error) {
	cc := cfg
	if cc.Kind == Zipf && cc.ZipfS == 0 {
		cc.ZipfS = 1.2
	}
	if err := cc.Validate(); err != nil {
		return nil, err
	}
	if readRatio < 0 || readRatio > 1 {
		return nil, fmt.Errorf("workload: readRatio 须在 [0,1] 内，得到 %v", readRatio)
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
		return nil, fmt.Errorf("workload: 不支持的 Kind %q", cc.Kind)
	}

	return g, nil
}

// Next 返回序列下标 i（从 0 起）对应的操作。驱动须按 i 递增顺序调用以复现同一轨迹。
func (g *Generator) Next(i int64) Op {
	g.opIdx = i
	k := g.nextKey()
	var kind OpKind
	switch {
	case g.readRatio >= 1:
		kind = OpGet
	case g.readRatio <= 0:
		kind = OpSet
	default:
		if g.rng.Float64() < g.readRatio {
			kind = OpGet
		} else {
			kind = OpSet
		}
	}
	return Op{Kind: kind, Key: k}
}
