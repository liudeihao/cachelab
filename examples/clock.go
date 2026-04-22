package examples

import (
	"sync"

	"github.com/cachespec/cachelab/cache"
)

// Clock 为 CLOCK（二次机会）近似 LRU：环形扫描，引用位为真时给第二次机会再清位。
// 教学上常用于对比「硬件友好、实现简单」与 LRU 链表维护成本。
type Clock struct {
	cap   int
	mu    sync.Mutex
	slots []clockSlot
	hand  int
	idx   map[int64]int
}

type clockSlot struct {
	key   int64
	ref   bool
	valid bool
}

// NewClock 返回定容 CLOCK；cap<=0 时按 1 处理。
func NewClock(cap int) cache.Cache[int64, struct{}] {
	if cap <= 0 {
		cap = 1
	}
	return &Clock{
		cap:   cap,
		slots: make([]clockSlot, cap),
		idx:   make(map[int64]int, cap),
	}
}

func (c *Clock) Get(k int64) (struct{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if i, ok := c.idx[k]; ok {
		c.slots[i].ref = true
		return struct{}{}, true
	}
	return struct{}{}, false
}

func (c *Clock) Set(k int64, _ struct{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if i, ok := c.idx[k]; ok {
		c.slots[i].ref = true
		return
	}
	if len(c.idx) < c.cap {
		for j := 0; j < c.cap; j++ {
			if !c.slots[j].valid {
				c.slots[j] = clockSlot{key: k, ref: true, valid: true}
				c.idx[k] = j
				return
			}
		}
	}
	for {
		j := c.hand % c.cap
		c.hand++
		if !c.slots[j].valid {
			continue
		}
		if c.slots[j].ref {
			c.slots[j].ref = false
		} else {
			delete(c.idx, c.slots[j].key)
			c.slots[j] = clockSlot{key: k, ref: true, valid: true}
			c.idx[k] = j
			return
		}
	}
}
