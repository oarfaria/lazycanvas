package ui

import (
	"fmt"

	"github.com/oarfaria/lazycanvas/internal/canvas"

	"github.com/jesseduffield/gocui"
)

const gradesModalName = "grades-modal"

// openGradesModal shows a report-card-style rollup: one row per active
// course with its current score/grade. Read-only, so it reuses the
// text-scroll modal pattern (bindModalKeys) rather than Files' row-selection
// one — there's no per-row action to take here.
func (a *App) openGradesModal(g *gocui.Gui, v *gocui.View) error {
	// Global keybinding, so it'd otherwise still fire on top of an already
	// open modal — same reasoning as startFilter/openHelpModal.
	if a.activeModal != "" || a.filterOpen {
		return nil
	}

	x0, y0, x1, y1 := centeredModalRect(g, 6, 2)
	if x1 <= x0 || y1 <= y0 {
		return nil
	}

	mv, err := g.SetView(gradesModalName, x0, y0, x1, y1, 0)
	if err != nil {
		if !isUnknownView(err) {
			return err
		}
		mv.Title = "Grades"
		mv.Wrap = true
		mv.FrameColor = activeBorderColor
		mv.TitleColor = activeBorderColor
	}

	mv.Clear()
	fmt.Fprint(mv, "loading grades...")
	mv.SetOrigin(0, 0)
	mv.SetCursor(0, 0)

	a.activeModal = "grades"

	if _, err := g.SetViewOnTop(gradesModalName); err != nil {
		return err
	}
	if _, err := g.SetCurrentView(gradesModalName); err != nil {
		return err
	}

	a.loadGrades()

	return a.refreshStatus(g)
}

// loadGrades fetches grades in the background, live each time — not cached,
// same as Course Files, since this is an on-demand look-up.
func (a *App) loadGrades() {
	go func() {
		courses, err := a.client.ListCoursesWithGrades()

		a.g.Update(func(g *gocui.Gui) error {
			if a.activeModal != "grades" {
				return nil
			}

			v, verr := g.View(gradesModalName)
			if verr != nil {
				return nil
			}

			v.Clear()

			if err != nil {
				fmt.Fprint(v, filesErrorMessage(err))
				return nil
			}

			if len(courses) == 0 {
				fmt.Fprintln(v, "no active courses")
				return nil
			}

			rows := make([][]string, len(courses))
			for i, c := range courses {
				rows[i] = []string{gradeLine(c), c.Name}
			}
			for _, line := range alignRows(rows) {
				fmt.Fprintln(v, line)
			}
			return nil
		})
	}()
}

func (a *App) closeGradesModal(g *gocui.Gui, v *gocui.View) error {
	if err := g.DeleteView(gradesModalName); err != nil && !isUnknownView(err) {
		return err
	}
	a.activeModal = ""
	if _, err := g.SetCurrentView(viewOrder[a.focused]); err != nil {
		return err
	}
	return a.refreshStatus(g)
}

// gradeLine renders a course's current score/grade, or a dim placeholder
// icon when there's nothing graded yet — which is the common case, not an
// edge case, since most courses have nothing graded at any given point in
// the term.
func gradeLine(c canvas.CourseGrade) string {
	enrollment, ok := c.StudentEnrollment()
	if !ok || enrollment.ComputedCurrentScore == nil {
		return colorize(ansiDim, iconNotGraded)
	}

	line := fmt.Sprintf("%.1f%%", *enrollment.ComputedCurrentScore)

	letter := enrollment.ComputedCurrentLetterGrade
	if letter == nil || *letter == "" {
		letter = enrollment.ComputedCurrentGrade
	}
	if letter != nil && *letter != "" {
		line += fmt.Sprintf(" (%s)", *letter)
	}

	return line
}
