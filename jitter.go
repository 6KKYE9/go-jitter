package main

import (
	"math/rand"
	"time"
)

// Backoff 指数退避 + 抖动生成器。
// base 是初始间隔，factor 是每次翻的倍数，cap 是上限。
type Backoff struct {
	base    time.Duration
	factor  float64
	cap     time.Duration
	randf   func() float64
	attempt int
}

func New(base time.Duration, factor float64, capDur time.Duration) *Backoff {
	return &Backoff{
		base:    base,
		factor:  factor,
		cap:     capDur,
		randf:   rand.New(rand.NewSource(time.Now().UnixNano())).Float64,
		attempt: 0,
	}
}

// Next 返回下一次该等多久：base * factor^attempt，带 ±20% 抖动，且不超过 cap。
func (b *Backoff) Next() time.Duration {
	mult := 1.0
	for i := 0; i < b.attempt; i++ {
		mult *= b.factor
	}
	d := time.Duration(float64(b.base) * mult)
	if d > b.cap {
		d = b.cap
	}
	// 抖动：在 [0.8, 1.2] 之间随机
	j := 0.8 + b.randf()*0.4
	d = time.Duration(float64(d) * j)
	b.attempt++
	return d
}

// Reset 重头来过
func (b *Backoff) Reset() {
	b.attempt = 0
}
