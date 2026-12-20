package lowpower

import "testing"

func TestDecide(t *testing.T) {
	strong := Machine{CPUs: 8, RAMMB: 16384}
	cases := []struct {
		mode   string
		m      Machine
		on     bool
		reason string
	}{
		{"", strong, false, ReasonNotNeeded},
		{"garbage", strong, false, ReasonNotNeeded},
		{Auto, strong, false, ReasonNotNeeded},
		{On, strong, true, ReasonUser},
		{Off, Machine{CPUs: 2, RAMMB: 2048, Software: true}, false, ReasonOff},
		{Auto, Machine{CPUs: 8, RAMMB: 16384, Software: true}, true, ReasonSoftware},
		{Auto, Machine{CPUs: 8, RAMMB: 3900}, true, ReasonRAM},
		{Auto, Machine{CPUs: 2, RAMMB: 8192}, true, ReasonCPU},
		{Auto, Machine{CPUs: 4, RAMMB: 8192}, false, ReasonNotNeeded}, // i3/i5 with iGPU stays fast
		{Auto, Machine{}, false, ReasonNotNeeded},                     // unknown values never switch it on
	}
	for _, c := range cases {
		on, r := Decide(c.mode, c.m)
		if on != c.on || r != c.reason {
			t.Errorf("Decide(%q, %+v) = %v,%s; want %v,%s", c.mode, c.m, on, r, c.on, c.reason)
		}
	}
}

func TestDecoded(t *testing.T) {
	for _, c := range []struct {
		grid int
		on   bool
		want int
	}{{64, true, Cap}, {64, false, 64}, {9, true, 9}, {16, true, 16}, {25, true, 16}} {
		if got := Decoded(c.grid, c.on); got != c.want {
			t.Errorf("Decoded(%d,%v)=%d want %d", c.grid, c.on, got, c.want)
		}
	}
}
