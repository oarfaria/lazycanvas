package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/oarfaria/lazycanvas/internal/canvas"

	"github.com/jesseduffield/gocui"
)

const filesModalName = "files-modal"

// openFilesModal opens the Course Files browser for whichever course line
// is currently selected in Courses. Bound only to the "courses" view, so
// (unlike the global overlays) it can never fire on top of another modal —
// gocui only dispatches it when "courses" is the current view.
func (a *App) openFilesModal(g *gocui.Gui, v *gocui.View) error {
	idx := selectedIndex(v)
	if idx < 0 || idx >= len(a.visibleCourses) {
		return nil
	}
	course := a.visibleCourses[idx]

	x0, y0, x1, y1 := centeredModalRect(g, 6, 2)
	if x1 <= x0 || y1 <= y0 {
		return nil
	}

	mv, err := g.SetView(filesModalName, x0, y0, x1, y1, 0)
	if err != nil {
		if !isUnknownView(err) {
			return err
		}
		mv.Highlight = true
		mv.FrameColor = activeBorderColor
		mv.TitleColor = activeBorderColor
	}

	a.filesCourseID = course.ID
	a.filesCourseName = course.Name
	a.files = nil
	a.filesChecked = map[int]bool{}
	a.activeModal = "files"

	mv.Title = fmt.Sprintf("Files: %s", course.Name)
	mv.Clear()
	fmt.Fprint(mv, "loading files...")
	mv.SetOrigin(0, 0)
	mv.SetCursor(0, 0)

	if _, err := g.SetViewOnTop(filesModalName); err != nil {
		return err
	}
	if _, err := g.SetCurrentView(filesModalName); err != nil {
		return err
	}

	a.loadFiles(course.ID)

	return a.refreshStatus(g)
}

// loadFiles fetches a course's file list in the background. Not cached to
// disk like courses/assignments/todo — this is an on-demand action, not
// part of the daily dashboard.
func (a *App) loadFiles(courseID int) {
	go func() {
		files, err := a.client.ListFiles(courseID)

		a.g.Update(func(g *gocui.Gui) error {
			// The modal may have been closed, or reopened for a different
			// course, before this fetch returned — don't clobber it with
			// stale data.
			if a.activeModal != "files" || a.filesCourseID != courseID {
				return nil
			}

			v, verr := g.View(filesModalName)
			if verr != nil {
				return nil
			}

			if err != nil {
				v.Clear()
				fmt.Fprint(v, filesErrorMessage(err))
				return nil
			}

			a.files = files
			return a.renderFilesModal(g)
		})
	}()
}

// filesErrorMessage turns a ListFiles error into something readable in the
// modal — not the raw HTTP status + JSON body Canvas returns. 403/401/404
// on this endpoint almost always just means the course has file access
// turned off for students (common for admin/coordination course shells),
// which isn't really an "error" from the user's point of view.
func filesErrorMessage(err error) string {
	var statusErr *canvas.StatusError
	if errors.As(err, &statusErr) {
		switch statusErr.Code {
		case 401, 403, 404:
			return "no files available for this course"
		}
	}
	return fmt.Sprintf("couldn't load files: %v", err)
}

// renderFilesModal redraws the checkbox list. Deliberately doesn't touch
// cursor/origin, so toggling a checkbox doesn't jump the selection.
func (a *App) renderFilesModal(g *gocui.Gui) error {
	v, err := g.View(filesModalName)
	if err != nil {
		return err
	}

	v.Clear()

	if len(a.files) == 0 {
		fmt.Fprintln(v, "no files in this course")
		return nil
	}

	rows := make([][]string, len(a.files))
	for i, f := range a.files {
		box := iconCheckboxEmpty
		if a.filesChecked[i] {
			box = iconCheckboxChecked
		}
		rows[i] = []string{box, humanizeSize(f.Size), fileDisplayName(f)}
	}
	for _, line := range alignRows(rows) {
		fmt.Fprintln(v, line)
	}
	return nil
}

func (a *App) toggleFileSelection(g *gocui.Gui, v *gocui.View) error {
	idx := selectedIndex(v)
	if idx < 0 || idx >= len(a.files) {
		return nil
	}
	a.filesChecked[idx] = !a.filesChecked[idx]
	return a.renderFilesModal(g)
}

func (a *App) closeFilesModal(g *gocui.Gui, v *gocui.View) error {
	if err := a.teardownFilesModal(g); err != nil {
		return err
	}
	return a.refreshStatus(g)
}

func (a *App) teardownFilesModal(g *gocui.Gui) error {
	if err := g.DeleteView(filesModalName); err != nil && !isUnknownView(err) {
		return err
	}
	a.activeModal = ""
	a.files = nil
	a.filesChecked = nil
	_, err := g.SetCurrentView("courses")
	return err
}

// downloadState is a download attempt's outcome — zero value (pending) is
// what a freshly built downloadItem reads as before its turn comes up.
type downloadState int

const (
	downloadPending downloadState = iota
	downloadDone
	downloadSkipped
	downloadFailed
)

type downloadItem struct {
	file   canvas.File
	state  downloadState
	errMsg string
}

func downloadIcon(state downloadState) string {
	switch state {
	case downloadDone, downloadSkipped:
		return iconDone
	case downloadFailed:
		return iconMissing
	default:
		return iconCheckboxChecked
	}
}

func downloadRowColor(state downloadState) string {
	switch state {
	case downloadDone:
		return ansiGreen
	case downloadFailed:
		return ansiRed
	default: // pending (shouldn't happen by the time this is shown) or skipped
		return ansiDim
	}
}

// startFileDownload closes the modal immediately and downloads whatever was
// checked in the background — it deliberately does *not* keep the modal
// open to show progress: that made it look like the window had to stay
// open for the download to happen. Instead, a popup announces the result
// once it's actually done (see showDownloadResult), wherever you are by
// then.
func (a *App) startFileDownload(g *gocui.Gui, v *gocui.View) error {
	var selected []canvas.File
	for i, f := range a.files {
		if a.filesChecked[i] {
			selected = append(selected, f)
		}
	}
	courseName := a.filesCourseName

	if err := a.teardownFilesModal(g); err != nil {
		return err
	}

	if len(selected) == 0 {
		a.message = colorize(ansiDim, "no files selected")
		return a.refreshStatus(g)
	}

	dir := sanitizeFilename(courseName)
	if dir == "" {
		dir = "course"
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}

	a.message = colorize(ansiDim, fmt.Sprintf("downloading %d file(s)...", len(selected)))
	if err := a.refreshStatus(g); err != nil {
		return err
	}

	go a.runDownloads(dir, absDir, selected)

	return nil
}

// runDownloads saves each file into dir sequentially, then reports the
// full result at once (via showDownloadResult) — nothing here touches the
// UI incrementally, since nothing is watching live anymore. A file already
// present (from a previous run) is skipped; a genuine collision — two
// different files in this batch sanitizing to the same name — gets a
// numeric suffix instead of overwriting.
func (a *App) runDownloads(dir, absDir string, files []canvas.File) {
	items := make([]downloadItem, len(files))
	for i, f := range files {
		items[i] = downloadItem{file: f}
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		for i := range items {
			items[i].state = downloadFailed
			items[i].errMsg = err.Error()
		}
		a.g.Update(func(g *gocui.Gui) error {
			return a.showDownloadResult(g, absDir, 0, 0, items, []string{"creating " + dir + ": " + err.Error()})
		})
		return
	}

	seen := map[string]bool{}
	var downloaded, skipped int
	var failures []string

	for i, f := range files {
		name := sanitizeFilename(fileDisplayName(f))
		if name == "" {
			name = fmt.Sprintf("file-%d", f.ID)
		}
		dest := filepath.Join(dir, name)

		if seen[name] {
			ext := filepath.Ext(name)
			base := strings.TrimSuffix(name, ext)
			for n := 2; ; n++ {
				candidate := fmt.Sprintf("%s (%d)%s", base, n, ext)
				if !seen[candidate] {
					name = candidate
					dest = filepath.Join(dir, name)
					break
				}
			}
		} else if _, err := os.Stat(dest); err == nil {
			items[i].state = downloadSkipped
			skipped++
			seen[name] = true
			continue
		}
		seen[name] = true

		if err := a.downloadOne(f.URL, dest); err != nil {
			items[i].state = downloadFailed
			items[i].errMsg = err.Error()
			failures = append(failures, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		items[i].state = downloadDone
		downloaded++
	}

	a.g.Update(func(g *gocui.Gui) error {
		return a.showDownloadResult(g, absDir, downloaded, skipped, items, failures)
	})
}

func (a *App) downloadOne(url, dest string) error {
	rc, err := a.client.DownloadFile(url)
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, rc)
	return err
}

func downloadSummary(dir string, downloaded, skipped int, failures []string) string {
	var parts []string
	if downloaded > 0 {
		parts = append(parts, fmt.Sprintf("downloaded %d", downloaded))
	}
	if skipped > 0 {
		parts = append(parts, fmt.Sprintf("skipped %d (already present)", skipped))
	}
	if len(failures) > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", len(failures)))
	}
	if len(parts) == 0 {
		return colorize(ansiDim, "nothing downloaded")
	}

	msg := strings.Join(parts, ", ") + " — " + dir
	if len(failures) > 0 {
		msg += ": " + strings.Join(failures, "; ")
		return colorize(ansiRed, msg)
	}
	return colorize(ansiGreen, msg)
}

func fileDisplayName(f canvas.File) string {
	if f.DisplayName != "" {
		return f.DisplayName
	}
	return f.Filename
}

// sanitizeFilename makes a server-provided name safe to join into a
// filesystem path. Replaces separator characters rather than taking
// filepath.Base of the name — course/file names here can legitimately
// contain "/" as punctuation (e.g. a term like "2026/2"), and Base would
// silently truncate to whatever follows the last one instead of keeping
// the full name. Replacing removes every character that could be
// interpreted as a path separator, which defends against traversal just as
// well without that truncation.
func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	name = strings.NewReplacer("/", "-", "\\", "-", "\x00", "").Replace(name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return ""
	}
	return name
}

func humanizeSize(n int) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := int64(n) / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
