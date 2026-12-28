// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package stream

import (
	"fmt"
	"testing"
)

func TestFlying(t *testing.T) {
	var c Conn
	a := c.laneOf(2)
	ps := make([]*sentPacket, 33)
	for i := range ps {
		ps[i] = &sentPacket{pn: uint64(3*i + 1), on: a}
	}
	check := func() {
		t.Helper()
		for n := 0; n <= len(ps); n++ {
			for cut := uint64(0); cut <= 101; cut++ {
				c.far.settled = cut
				want := 0
				for _, p := range ps[:n] {
					if p.pn >= c.passed(p.on) {
						want++
					}
				}
				if got := c.flying(ps[:n]); got != want {
					t.Fatalf("%d paths, %d packets, settled %d: got %d, want %d", len(c.lanes), n, cut, got, want)
				}
			}
		}
	}
	check()
	c.ways = []uint64{0, 0, 49}
	check()
	// Only one path remains active, but the list still includes another.
	b := c.laneOf(1)
	a.here = true
	c.ways[1] = 80
	for i := 1; i < len(ps); i += 2 {
		ps[i].on = b
	}
	check()
}

func BenchmarkFlying(b *testing.B) {
	for _, n := range []int{16, 256, 1024} {
		for _, left := range []int{0, 1, n / 2, n} {
			b.Run(fmt.Sprintf("packets=%d/flying=%d", n, left), func(b *testing.B) {
				var c Conn
				l := c.laneOf(0)
				ps := make([]*sentPacket, n)
				for i := range ps {
					ps[i] = &sentPacket{pn: uint64(i + 1), on: l}
				}
				c.far.settled = uint64(n - left + 1)
				for b.Loop() {
					if c.flying(ps) != left {
						b.Fatal("wrong count")
					}
				}
			})
		}
	}
}
