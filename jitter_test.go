package main

import (
	"testing"
	"time"
)

func TestBackoffGrows(t *testing.T) {
	b := New(100*time.Millisecond, 2, 10*time.Second)
	b.randf = func() float64 { return 0.5 } // 抖动固定在 1.0 倍，方便断言
	d1 := b.Next()
	d2 := b.Next()
	if d2 <= d1 {
		t.Errorf("第二次该比第一次长: %v -> %v", d1, d2)
	}
	if d1 != 100*time.Millisecond {
		t.Errorf("第一次该是 base，得到 %v", d1)
	}
}

func TestBackoffCap(t *testing.T) {
	b := New(time.Second, 10, 3*time.Second)
	b.randf = func() float64 { return 0.5 }
	for i := 0; i < 5; i++ {
		if d := b.Next(); d > 3*time.Second {
			t.Errorf("超过上限: %v", d)
		}
	}
}

func TestReset(t *testing.T) {
	b := New(100*time.Millisecond, 2, time.Minute)
	b.randf = func() float64 { return 0.5 }
	b.Next()
	b.Next()
	b.Reset()
	if d := b.Next(); d != 100*time.Millisecond {
		t.Errorf("reset 后该回到 base，得到 %v", d)
	}
}
