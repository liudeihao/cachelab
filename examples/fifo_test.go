package examples

import "testing"

func TestFIFOEvictsOldest(t *testing.T) {
	c := NewFIFO(2)
	c.Set(1, struct{}{})
	c.Set(2, struct{}{})
	if _, ok := c.Get(1); !ok {
		t.Fatal("expected key 1 present")
	}
	c.Set(3, struct{}{})
	if _, ok := c.Get(1); ok {
		t.Fatal("expected key 1 evicted (FIFO head)")
	}
	if _, ok := c.Get(2); !ok {
		t.Fatal("expected key 2 still present")
	}
	if _, ok := c.Get(3); !ok {
		t.Fatal("expected key 3 present")
	}
}
