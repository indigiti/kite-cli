package main

import "testing"

func TestFitRect(t *testing.T) {
	cases := []struct{ r, w, want windowRect }{
		{windowRect{0, 0, 480, 820}, windowRect{0, 0, 1920, 760}, windowRect{0, 0, 480, 760}},
		{windowRect{-1800, -100, -1300, 800}, windowRect{-1920, 0, 0, 1040}, windowRect{-1800, 0, -1300, 900}},
		{windowRect{1850, 970, 2350, 1370}, windowRect{0, 0, 1920, 1040}, windowRect{1420, 640, 1920, 1040}},
		{windowRect{120, 30, 600, 700}, windowRect{0, 0, 1920, 1040}, windowRect{120, 30, 600, 700}},
	}
	for _, c := range cases {
		if got := fitRect(c.r, c.w); got != c.want {
			t.Errorf("got %+v want %+v", got, c.want)
		}
	}
}
