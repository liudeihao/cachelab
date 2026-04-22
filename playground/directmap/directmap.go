package directmap

import (
	"sync"

	"github.com/cachespec/cachelab/cache"
)

// DirectMap 是组相联度为 1 的「直接映射」缓存：槽位 i 只保存满足 slotIndex(key)==i 的键；
// 新键映射到已被占用的槽时会**不经历史信息**直接替换该槽（与 LRU 的全局顺序淘汰不同）。
// 适合作为 playground 示例，观察在 Zipf 等负载下与链表类策略的差异。
type DirectMap struct {
	cap   int
	mu    sync.Mutex
	slots []slot
}

type slot struct {
	key   int64
	valid bool
}

// New 创建定容直接映射缓存；cap<=0 时按 1 处理。
func New(cap int) cache.Cache[int64, struct{}] {
	if cap <= 0 {
		cap = 1
	}
	return &DirectMap{
		cap:   cap,
		slots: make([]slot, cap),
	}
}

func slotIndex(key int64, cap int) int {
	m := int64(cap)
	r := key % m
	if r < 0 {
		r += m
	}
	return int(r)
}

func (d *DirectMap) Get(k int64) (struct{}, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	i := slotIndex(k, d.cap)
	s := &d.slots[i]
	if s.valid && s.key == k {
		return struct{}{}, true
	}
	return struct{}{}, false
}

func (d *DirectMap) Set(k int64, _ struct{}) {
	d.mu.Lock()
	defer d.mu.Unlock()
	i := slotIndex(k, d.cap)
	s := &d.slots[i]
	s.key = k
	s.valid = true
}
