package main

import "testing"

func TestBeam(t *testing.T) {
	inst := uintptr(0)
	for id, want := range map[uintptr]bool{32513: true, 32512: false, 32649: false, 32644: false, 32646: false, 32515: false} {
		if got := beamShape(call("LoadCursorW", inst, id)); got != want {
			t.Errorf("pointer %d: %v", id, got)
		}
	}
	w := rect{0, 0, 1000, 800}
	for _, c := range []struct {
		app  string
		now  rect
		from point
		want bool
	}{{"chrome", w, point{300, 300}, true}, {"acrobat", w, point{300, 300}, true}, {"explorer", w, point{300, 300}, false}, {"chrome", rect{5, 5, 1005, 805}, point{300, 300}, false}, {"chrome", w, point{990, 300}, false}, {"chrome", w, point{300, 10}, false}} {
		if got := mayBeText(c.app, w, c.now, c.from, point{400, 300}, 96); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
