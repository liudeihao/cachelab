package examples

import (
	"container/list"
	"sync"

	"github.com/cachespec/cachelab/cache"
)

// LRU 为基于 int64 键、空值 struct{} 的小型线程安全 LRU。
type LRU struct {
	cap int
	mu  sync.Mutex
	ll  *list.List
	m   map[int64]*list.Element
}

type lruEntry struct {
	key int64
}

// NewLRU 返回最多容纳 cap 条的 LRU；cap<=0 时按 1 处理。
func NewLRU(cap int) cache.Cache[int64, struct{}] {
	if cap <= 0 {
		cap = 1
	}
	return &LRU{
		cap: cap,
		ll:  list.New(),
		m:   make(map[int64]*list.Element, cap),
	}
}

func (l *LRU) Get(k int64) (struct{}, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e, ok := l.m[k]; ok {
		l.ll.MoveToFront(e)
		return struct{}{}, true
	}
	return struct{}{}, false
}

func (l *LRU) Set(k int64, _ struct{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e, ok := l.m[k]; ok {
		l.ll.MoveToFront(e)
		return
	}
	if l.ll.Len() >= l.cap {
		back := l.ll.Back()
		if back != nil {
			old := back.Value.(*lruEntry)
			delete(l.m, old.key)
			l.ll.Remove(back)
		}
	}
	ent := &lruEntry{key: k}
	e := l.ll.PushFront(ent)
	l.m[k] = e
}
