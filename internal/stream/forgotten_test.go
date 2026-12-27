// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package stream

import (
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

func TestForgottenExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newConn(Config{Client: true})
		now := time.Now()
		for i := range 1025 {
			c.givenUp(uint64(2*i+2), now)
		}
		c.reap(nil)
		// A reset may carry a timestamp older than any in the last sweep.
		c.givenUp(3000, now.Add(-time.Second))
		c.lateData(2, 30)
		time.Sleep(time.Minute)
		c.reap(nil)
		if _, ok := c.forgotten[3000]; ok || len(c.forgotten) != 1025 || c.forgotten[2].high != 30 {
			t.Fatal("only the older entry should expire at the minute mark")
		}
		time.Sleep(time.Nanosecond)
		c.reap(nil)
		if len(c.forgotten) != 0 {
			t.Fatal("entries older than a minute survived")
		}
		now = time.Now()
		for i := range 1024 {
			c.givenUp(uint64(2*i+2), now)
		}
		time.Sleep(2 * time.Minute)
		c.reap(nil)
		if len(c.forgotten) != 1024 {
			t.Fatal("swept at the threshold")
		}
		c.givenUp(3000, time.Now())
		c.reap(nil)
		if _, ok := c.forgotten[3000]; !ok || len(c.forgotten) != 1 {
			t.Fatal("want just the new entry after crossing the threshold")
		}
	})
}

func BenchmarkForgotten(b *testing.B) {
	for _, n := range []int{1024, 1025, 2048, 8192} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			c := newConn(Config{Client: true})
			now := time.Now()
			for i := range n {
				c.givenUp(uint64(2*i+2), now)
			}
			c.reap(nil)
			b.Run("fresh", func(b *testing.B) {
				for b.Loop() {
					c.reap(nil)
				}
			})
			// Force a sweep each turn to include the cost of finding the next expiry.
			old := now.Add(-2 * time.Minute)
			b.Run("expired", func(b *testing.B) {
				for b.Loop() {
					c.givenUp(20000, old)
					c.reap(nil)
				}
			})
			if len(c.forgotten) != n {
				b.Fatal("unexpected number of entries")
			}
		})
	}
}
