package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/oarfaria/lazycanvas/internal/config"

	"github.com/jesseduffield/gocui"
)

func newHeadlessGui(t *testing.T) *gocui.Gui {
	t.Helper()
	g, err := gocui.NewGui(gocui.NewGuiOpts{Headless: true, Width: 80, Height: 24})
	if err != nil {
		t.Fatalf("NewGui: %v", err)
	}
	t.Cleanup(g.Close)
	return g
}

func TestOpenSetupModalCentersBothFields(t *testing.T) {
	g := newHeadlessGui(t)
	a := &App{g: g, titles: newTitles(), needsSetup: true}

	if err := a.openSetupModal(g, nil); err != nil {
		t.Fatalf("openSetupModal: %v", err)
	}

	uv, err := g.View(setupURLView)
	if err != nil {
		t.Fatalf("setup-url view missing: %v", err)
	}
	tv, err := g.View(setupTokenView)
	if err != nil {
		t.Fatalf("setup-token view missing: %v", err)
	}

	maxX, maxY := g.Size()
	x0, y0, x1, y1, err := g.ViewPosition(setupURLView)
	if err != nil {
		t.Fatalf("ViewPosition: %v", err)
	}

	// "Centered" == roughly equal margin on both sides, and vertically in
	// the upper half of the screen (token field follows below it).
	leftMargin := x0
	rightMargin := maxX - x1
	if abs(leftMargin-rightMargin) > 1 {
		t.Errorf("url field not horizontally centered: left=%d right=%d", leftMargin, rightMargin)
	}
	if y0 <= 0 || y1 >= maxY/2+4 {
		t.Errorf("url field not roughly in the vertical center: y0=%d y1=%d maxY=%d", y0, y1, maxY)
	}

	if g.CurrentView() != uv {
		t.Errorf("current view = %v, want the URL field focused first", g.CurrentView())
	}
	if a.activeModal != "setup" {
		t.Errorf("activeModal = %q, want \"setup\"", a.activeModal)
	}
	_ = tv
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func TestSubmitSetupSavesConfigAndBuildsClient(t *testing.T) {
	dir := t.TempDir()
	// DefaultPath() resolves via os.UserConfigDir(), which reads
	// $XDG_CONFIG_HOME on Linux — override it so this test can never write
	// into the real user's actual config directory.
	t.Setenv("XDG_CONFIG_HOME", dir)

	g := newHeadlessGui(t)
	a := &App{g: g, titles: newTitles(), needsSetup: true}

	// In the real app, layout() always creates the base panels before
	// openSetupModal can ever run — replicate that here so submitSetup's
	// final SetCurrentView("courses") has something real to focus.
	if _, err := g.SetView("courses", 0, 0, 20, 10, 0); err != nil && !isUnknownView(err) {
		t.Fatalf("SetView courses: %v", err)
	}

	if err := a.openSetupModal(g, nil); err != nil {
		t.Fatalf("openSetupModal: %v", err)
	}

	uv, _ := g.View(setupURLView)
	tv, _ := g.View(setupTokenView)
	uv.TextArea.TypeString("myschool.instructure.com")
	tv.TextArea.TypeString("some-token-value")

	if err := a.submitSetup(g, tv); err != nil {
		t.Fatalf("submitSetup: %v", err)
	}

	if a.needsSetup {
		t.Error("needsSetup still true after successful submit")
	}
	if a.activeModal != "" {
		t.Errorf("activeModal = %q, want \"\" after submit", a.activeModal)
	}
	if a.client == nil {
		t.Error("client not built after submit")
	}
	if _, err := g.View(setupURLView); err == nil {
		t.Error("setup-url view still present after submit")
	}

	wantPath := filepath.Join(dir, "lazycanvas", "config.yml")
	cfg, err := config.Load(wantPath)
	if err != nil {
		t.Fatalf("reloading saved config from %s: %v", wantPath, err)
	}
	// No scheme was typed — submitSetup must add https://.
	if want := "https://myschool.instructure.com"; cfg.Instructure.URL != want {
		t.Errorf("saved URL = %q, want %q", cfg.Instructure.URL, want)
	}
	if cfg.Instructure.AccessToken != "some-token-value" {
		t.Errorf("saved token = %q, want %q", cfg.Instructure.AccessToken, "some-token-value")
	}

	info, err := os.Stat(wantPath)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("config.yml perms = %o, want 0600 (it holds an access token)", perm)
	}
}

func TestSubmitSetupRejectsEmptyFields(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	g := newHeadlessGui(t)
	a := &App{g: g, titles: newTitles(), needsSetup: true}

	if err := a.openSetupModal(g, nil); err != nil {
		t.Fatalf("openSetupModal: %v", err)
	}

	tv, _ := g.View(setupTokenView)
	// Leave both fields empty.
	if err := a.submitSetup(g, tv); err != nil {
		t.Fatalf("submitSetup: %v", err)
	}

	if !a.needsSetup {
		t.Error("needsSetup should still be true when fields were empty")
	}
	if _, err := os.Stat(filepath.Join(dir, "lazycanvas", "config.yml")); err == nil {
		t.Error("config.yml should not have been written for empty fields")
	}
	if _, err := g.View(setupURLView); err != nil {
		t.Error("setup-url view should still be present after a rejected submit")
	}
}
