package ui

import (
	"fmt"
	"strings"

	"github.com/oarfaria/lazycanvas/internal/canvas"

	"github.com/jesseduffield/gocui"
)

const filterViewName = "filter"

func filterCourses(courses []canvas.Course, query string) []canvas.Course {
	if query == "" {
		return courses
	}
	q := strings.ToLower(query)
	out := make([]canvas.Course, 0, len(courses))
	for _, c := range courses {
		if strings.Contains(strings.ToLower(c.Name), q) {
			out = append(out, c)
		}
	}
	return out
}

func filterAssignments(assignments []canvas.Assignment, query string) []canvas.Assignment {
	if query == "" {
		return assignments
	}
	q := strings.ToLower(query)
	out := make([]canvas.Assignment, 0, len(assignments))
	for _, a := range assignments {
		if strings.Contains(strings.ToLower(a.Name), q) {
			out = append(out, a)
		}
	}
	return out
}

func filterTodo(items []canvas.TodoItem, query string, courseName func(int) string) []canvas.TodoItem {
	if query == "" {
		return items
	}
	q := strings.ToLower(query)
	out := make([]canvas.TodoItem, 0, len(items))
	for _, item := range items {
		name := strings.ToLower(item.Assignment.Name)
		course := strings.ToLower(courseName(item.CourseID))
		if strings.Contains(name, q) || strings.Contains(course, q) {
			out = append(out, item)
		}
	}
	return out
}

func countTitle(base string, visible, total int) string {
	if visible == total {
		return fmt.Sprintf("%s (%d)", base, total)
	}
	return fmt.Sprintf("%s (%d/%d)", base, visible, total)
}

// startFilter opens the shared filter input — global, not tied to whichever
// panel is focused, since it filters Courses, Assignments, and To-do all at
// once.
func (a *App) startFilter(g *gocui.Gui, v *gocui.View) error {
	// Global keybinding, so it'd otherwise still fire on top of an already
	// open modal (modals aren't Editable, so they don't suppress it).
	if a.activeModal != "" {
		return nil
	}

	if cur := g.CurrentView(); cur != nil {
		a.filterReturnTo = cur.Name()
	} else {
		a.filterReturnTo = viewOrder[a.focused]
	}

	// A single-line input near the top of the screen, not a full overlay.
	maxX, _ := g.Size()
	const sideMargin = 8
	x0, y0 := sideMargin, 1
	x1, y1 := maxX-sideMargin-1, 3
	if x1 <= x0 || y1 <= y0 {
		return nil
	}

	fv, err := g.SetView(filterViewName, x0, y0, x1, y1, 0)
	if err != nil {
		if !isUnknownView(err) {
			return err
		}
		fv.Editable = true
		fv.Editor = gocui.EditorFunc(a.filterEdit)
	}
	fv.Clear()
	fv.Title = "Filter (Courses / Assignments / To-do)"
	fv.FrameColor = activeBorderColor
	fv.TitleColor = activeBorderColor

	a.filterOpen = true
	g.Cursor = true

	if _, err := g.SetViewOnTop(filterViewName); err != nil {
		return err
	}
	if _, err := g.SetCurrentView(filterViewName); err != nil {
		return err
	}
	return a.refreshStatus(g)
}

// filterEdit is a gocui.Editor: it performs normal text editing, then
// re-filters and re-renders every filterable panel on every keystroke.
func (a *App) filterEdit(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) bool {
	handled := gocui.DefaultEditor.Edit(v, key, ch, mod)
	a.filterQuery = v.TextArea.GetContent()
	a.refilterAll(a.g)
	return handled
}

// refilterAll re-applies the shared filter query to Courses, Assignments,
// and To-do, resetting each one's selection to the top since its visible
// content just changed.
func (a *App) refilterAll(g *gocui.Gui) error {
	if err := a.renderCourses(g, a.courses); err != nil {
		return err
	}
	if err := a.renderAssignments(g, a.assignments); err != nil {
		return err
	}
	if err := a.renderTodo(g, a.todo); err != nil {
		return err
	}

	for _, name := range []string{"courses", "assignments", "dashboard"} {
		if v, err := g.View(name); err == nil {
			v.SetOrigin(0, 0)
			v.SetCursor(0, 0)
		}
	}
	return nil
}

// closeFilter dismisses the filter input. Esc clears the query; Enter keeps
// whatever's currently typed as the active (persistent) filter.
func (a *App) closeFilter(clear bool) func(g *gocui.Gui, v *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		if err := g.DeleteView(filterViewName); err != nil && !isUnknownView(err) {
			return err
		}
		g.Cursor = false
		a.filterOpen = false

		if clear {
			a.filterQuery = ""
			if err := a.refilterAll(g); err != nil {
				return err
			}
		}

		if _, err := g.SetCurrentView(a.filterReturnTo); err != nil {
			return err
		}
		return a.refreshStatus(g)
	}
}
