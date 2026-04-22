package examples

import "testing"

func TestClockInsertAndHit(t *testing.T) {
	c := NewClock(2)
	c.Set(10, struct{}{})
	if _, ok := c.Get(10); !ok {
		t.Fatal("expected hit after set")
	}
	c.Set(20, struct{}{})
	if _, ok := c.Get(20); !ok {
		t.Fatal("expected second key")
	}
}
