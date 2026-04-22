package impl

import (
	"container/list"
	"sync"

	"github.com/cachespec/cachelab/cache"
)

// LRU is a small thread-safe LRU over int64 keys and empty values.
type LRU struct {
	cap int
	mu  sync.Mutex
	ll  *list.List
	m   map[int64]*list.Element
}

type lruEntry struct {
	key int64
}

// NewLRU returns an LRU cache with at most cap entries.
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
