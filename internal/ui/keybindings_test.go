package ui

import (
	"testing"

	"github.com/oarfaria/lazycanvas/internal/canvas"

	"github.com/jesseduffield/gocui"
)

// TestMoveCursorScrollsOnShortView exercises the exact bug reported against
// the running app: on a view too short to show every row (like the
// deliberately compact Courses panel), moving the cursor past the visible
// area must scroll the origin to follow it. Uses gocui's headless mode so it
// runs without a real terminal.
func TestMoveCursorScrollsOnShortView(t *testing.T) {
	g, err := gocui.NewGui(gocui.NewGuiOpts{Headless: true, Width: 40, Height: 20})
	if err != nil {
		t.Fatalf("NewGui: %v", err)
	}
	defer g.Close()

	// A view 5 rows tall (InnerHeight = 3, since Size() includes the frame)
	// holding 10 items — more than fit on screen at once.
	v, err := g.SetView("courses", 0, 0, 20, 4, 0)
	if err != nil && !isUnknownView(err) {
		t.Fatalf("SetView: %v", err)
	}

	if _, innerHeight := v.InnerSize(); innerHeight != 3 {
		t.Fatalf("InnerHeight = %d, want 3 (sanity check on view geometry)", innerHeight)
	}

	const itemCount = 10
	courses := make([]canvas.Course, itemCount)
	// itemCount("courses") reads visibleCourses (what's actually rendered),
	// not courses — mirrors what renderCourses does when unfiltered.
	a := &App{courses: courses, visibleCourses: courses}

	// Move down 9 times (to the last item) and confirm the cursor never
	// exceeds the visible rows and the origin scrolls to keep the selected
	// row's absolute index (origin+cursor) correct at each step.
	for step := 1; step <= itemCount-1; step++ {
		if err := a.moveCursor(v, 1); err != nil {
			t.Fatalf("moveCursor step %d: %v", step, err)
		}

		_, innerHeight := v.InnerSize()
		_, cy := v.Cursor()
		_, oy := v.Origin()

		if cy < 0 || cy >= innerHeight {
			t.Fatalf("step %d: cursor y = %d, out of visible range [0,%d)", step, cy, innerHeight)
		}
		if got, want := oy+cy, step; got != want {
			t.Fatalf("step %d: selected index = %d, want %d", step, got, want)
		}
	}

	// One more move past the last item must be a no-op (already clamped).
	if err := a.moveCursor(v, 1); err != nil {
		t.Fatalf("moveCursor past end: %v", err)
	}
	_, cy := v.Cursor()
	_, oy := v.Origin()
	if oy+cy != itemCount-1 {
		t.Fatalf("selected index after overshoot = %d, want %d", oy+cy, itemCount-1)
	}
}
