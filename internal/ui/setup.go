package ui

import (
	"strings"

	"github.com/oarfaria/lazycanvas/internal/canvas"
	"github.com/oarfaria/lazycanvas/internal/config"

	"github.com/jesseduffield/gocui"
)

const (
	setupURLView   = "setup-url"
	setupTokenView = "setup-token"
)

// setupRects computes two centered, stacked field boxes — reads as one
// form even though gocui only has flat, independent views. Each is 3 rows
// tall (Height()=3 -> InnerHeight()=1, the same lesson learned from the
// footer: InnerSize() always subtracts 2 for a border).
func setupRects(g *gocui.Gui) (url, token [4]int) {
	maxX, maxY := g.Size()
	const widthRatio = 0.7
	const fieldHeight = 3
	const gap = 1

	width := int(float64(maxX) * widthRatio)
	x0 := (maxX - width) / 2
	x1 := x0 + width

	totalHeight := fieldHeight*2 + gap
	y0 := (maxY - totalHeight) / 2

	url = [4]int{x0, y0, x1, y0 + fieldHeight - 1}
	tokenY0 := y0 + fieldHeight + gap
	token = [4]int{x0, tokenY0, x1, tokenY0 + fieldHeight - 1}
	return url, token
}

// openSetupModal shows the first-run config form — two centered fields for
// the Canvas URL and access token, since config.yml doesn't exist yet.
func (a *App) openSetupModal(g *gocui.Gui, v *gocui.View) error {
	urlRect, tokenRect := setupRects(g)

	uv, err := g.SetView(setupURLView, urlRect[0], urlRect[1], urlRect[2], urlRect[3], 0)
	if err != nil {
		if !isUnknownView(err) {
			return err
		}
		uv.Title = "Canvas URL (e.g. https://yourschool.instructure.com)"
		uv.Editable = true
		uv.Editor = gocui.DefaultEditor
		uv.FrameColor = activeBorderColor
		uv.TitleColor = activeBorderColor
	}

	tv, err := g.SetView(setupTokenView, tokenRect[0], tokenRect[1], tokenRect[2], tokenRect[3], 0)
	if err != nil {
		if !isUnknownView(err) {
			return err
		}
		tv.Title = "Access Token (Canvas > Account > Settings > New Access Token)"
		tv.Editable = true
		tv.Editor = gocui.DefaultEditor
		tv.FrameColor = gocui.ColorDefault
		tv.TitleColor = gocui.ColorDefault
	}

	a.activeModal = "setup"
	g.Cursor = true

	if _, err := g.SetViewOnTop(setupURLView); err != nil {
		return err
	}
	if _, err := g.SetViewOnTop(setupTokenView); err != nil {
		return err
	}
	if _, err := g.SetCurrentView(setupURLView); err != nil {
		return err
	}

	return a.refreshStatus(g)
}

// focusSetupToken/focusSetupURL move focus between the two fields, and
// re-tint borders so the focused one matches the rest of the app's active
// border convention.
func (a *App) focusSetupToken(g *gocui.Gui, v *gocui.View) error {
	return a.focusSetupField(g, setupTokenView, setupURLView)
}

func (a *App) focusSetupURL(g *gocui.Gui, v *gocui.View) error {
	return a.focusSetupField(g, setupURLView, setupTokenView)
}

func (a *App) focusSetupField(g *gocui.Gui, focus, other string) error {
	if fv, err := g.View(focus); err == nil {
		fv.FrameColor = activeBorderColor
		fv.TitleColor = activeBorderColor
	}
	if ov, err := g.View(other); err == nil {
		ov.FrameColor = gocui.ColorDefault
		ov.TitleColor = gocui.ColorDefault
	}
	_, err := g.SetCurrentView(focus)
	return err
}

// submitSetup validates both fields, saves config.yml, builds the Canvas
// client, and starts the normal sync flow — the same thing Run() does when
// config.yml already existed.
func (a *App) submitSetup(g *gocui.Gui, v *gocui.View) error {
	uv, err := g.View(setupURLView)
	if err != nil {
		return err
	}
	tv, err := g.View(setupTokenView)
	if err != nil {
		return err
	}

	url := strings.TrimSpace(uv.TextArea.GetContent())
	token := strings.TrimSpace(tv.TextArea.GetContent())

	if url == "" || token == "" {
		a.message = colorize(ansiRed, "URL and access token are both required")
		return a.refreshStatus(g)
	}
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	path, err := config.DefaultPath()
	if err != nil {
		a.message = colorize(ansiRed, "couldn't resolve config path: "+err.Error())
		return a.refreshStatus(g)
	}

	cfg := &config.Config{Instructure: config.InstructureConfig{URL: url, AccessToken: token}}
	if err := config.Save(cfg, path); err != nil {
		a.message = colorize(ansiRed, "couldn't save config: "+err.Error())
		return a.refreshStatus(g)
	}

	if err := g.DeleteView(setupURLView); err != nil && !isUnknownView(err) {
		return err
	}
	if err := g.DeleteView(setupTokenView); err != nil && !isUnknownView(err) {
		return err
	}
	g.Cursor = false

	a.needsSetup = false
	a.activeModal = ""
	a.client = canvas.NewClient(cfg.Instructure.URL, cfg.Instructure.AccessToken)
	a.message = colorize(ansiGreen, "saved to "+path+" — syncing...")

	// Not fatal if "courses" isn't there — layout() runs before this can
	// ever fire in the real app, so it always exists by now, but nothing
	// here should hard-crash the whole app on a focus call.
	if _, err := g.SetCurrentView(viewOrder[a.focused]); err != nil && !isUnknownView(err) {
		return err
	}

	a.loadCourses()
	a.loadTodo()

	return a.refreshStatus(g)
}
