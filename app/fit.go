package main

// fitRect uses the monitor work area, not the full display (taskbar excluded).
type windowRect struct{ Left, Top, Right, Bottom int32 }

func fitRect(r, work windowRect) windowRect {
	w, h := r.Right-r.Left, r.Bottom-r.Top
	ww, wh := work.Right-work.Left, work.Bottom-work.Top
	if w <= 0 || h <= 0 || ww <= 0 || wh <= 0 {
		return r
	}
	if w > ww {
		w = ww
	}
	if h > wh {
		h = wh
	}
	x, y := r.Left, r.Top
	if x < work.Left {
		x = work.Left
	}
	if y < work.Top {
		y = work.Top
	}
	if x+w > work.Right {
		x = work.Right - w
	}
	if y+h > work.Bottom {
		y = work.Bottom - h
	}
	return windowRect{x, y, x + w, y + h}
}
