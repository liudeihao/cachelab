package examples

import (
	"container/list"
	"sync"

	"github.com/cachespec/cachelab/cache"
)

// FIFO 为先进先出队列淘汰：最早进入的键在超容时先被逐出。
// Get 命中不改变队列顺序（与 LRU 不同）；适合对比「时间局部性」场景下 FIFO 的劣势。
type FIFO struct {
	cap int
	mu  sync.Mutex
	ll  *list.List
	m   map[int64]*list.Element
}

type fifoEntry struct {
	key int64
}

// NewFIFO 返回定容 FIFO；cap<=0 时按 1 处理。
func NewFIFO(cap int) cache.Cache[int64, struct{}] {
	if cap <= 0 {
		cap = 1
	}
	return &FIFO{
		cap: cap,
		ll:  list.New(),
		m:   make(map[int64]*list.Element, cap),
	}
}

func (f *FIFO) Get(k int64) (struct{}, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.m[k]; ok {
		return struct{}{}, true
	}
	return struct{}{}, false
}

func (f *FIFO) Set(k int64, _ struct{}) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.m[k]; ok {
		return
	}
	if f.ll.Len() >= f.cap {
		front := f.ll.Front()
		if front != nil {
			old := front.Value.(*fifoEntry)
			delete(f.m, old.key)
			f.ll.Remove(front)
		}
	}
	ent := &fifoEntry{key: k}
	e := f.ll.PushBack(ent)
	f.m[k] = e
}
