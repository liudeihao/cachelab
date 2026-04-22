package directmap

import "testing"

func TestDirectMapSlotCollision(t *testing.T) {
	// cap=4：键 0 与 4 同槽，后写覆盖先写
	c := New(4)
	c.Set(0, struct{}{})
	if _, ok := c.Get(0); !ok {
		t.Fatal("expected 0 present")
	}
	c.Set(4, struct{}{})
	if _, ok := c.Get(0); ok {
		t.Fatal("expected 0 evicted by same-slot key 4")
	}
	if _, ok := c.Get(4); !ok {
		t.Fatal("expected 4 present")
	}
}
