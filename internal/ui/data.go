package ui

import (
	"fmt"
	"time"

	"github.com/oarfaria/lazycanvas/internal/cache"
	"github.com/oarfaria/lazycanvas/internal/canvas"

	"github.com/jesseduffield/gocui"
)

// renderCourses writes courses into the "courses" view and updates selection
// state. Cursor/origin are only reset on the very first render, so a
// background refresh doesn't yank the user's selection back to the top.
// Applies the shared filter query, if any.
func (a *App) renderCourses(g *gocui.Gui, courses []canvas.Course) error {
	v, err := g.View("courses")
	if err != nil {
		return err
	}

	firstRender := a.courses == nil
	a.courses = courses

	visible := filterCourses(courses, a.filterQuery)
	a.visibleCourses = visible
	a.titles["courses"] = countTitle("Courses", len(visible), len(courses))

	v.Clear()
	if firstRender {
		v.SetOrigin(0, 0)
		v.SetCursor(0, 0)
	}

	if len(visible) == 0 {
		if len(courses) == 0 {
			fmt.Fprintln(v, "no active courses — press s to sync")
		} else {
			fmt.Fprintln(v, "no matches")
		}
		return nil
	}
	for _, c := range visible {
		name := c.Name
		if c.ID == a.selectedCourseID {
			// Bold, not colored — the cursor's own selection highlight is
			// already green, and green-on-green text would be unreadable
			// when this row is also the one currently highlighted.
			name = colorize(ansiBold, name)
		}
		fmt.Fprintln(v, name)
	}
	return nil
}

func (a *App) renderAssignments(g *gocui.Gui, assignments []canvas.Assignment) error {
	v, err := g.View("assignments")
	if err != nil {
		return err
	}

	a.assignments = assignments

	visible := filterAssignments(assignments, a.filterQuery)
	a.visibleAssignments = visible

	courseName := "—"
	if c, ok := a.findCourse(a.selectedCourseID); ok {
		courseName = c.Name
	}
	a.titles["assignments"] = countTitle(fmt.Sprintf("Assignments: %s", courseName), len(visible), len(assignments))

	v.Clear()
	v.SetOrigin(0, 0)
	v.SetCursor(0, 0)

	if len(visible) == 0 {
		if len(assignments) == 0 {
			fmt.Fprintln(v, "no assignments")
		} else {
			fmt.Fprintln(v, "no matches")
		}
		return nil
	}

	rows := make([][]string, len(visible))
	for i, asn := range visible {
		due := iconNoDueDate
		if asn.DueAt != nil {
			due = formatDueRelative(*asn.DueAt)
		}
		rows[i] = []string{statusFor(asn).tag, due, asn.Name}
	}
	for i, line := range alignRows(rows) {
		fmt.Fprintln(v, colorize(statusFor(visible[i]).color, line))
	}
	return a.syncDetail(g, "assignments")
}

// renderTodo writes the merged cross-course to-do list into the "dashboard"
// view. Cursor/origin are only reset on the very first render, matching
// renderCourses. Rows show the assignment's own name — not its course,
// since this list already spans every course.
func (a *App) renderTodo(g *gocui.Gui, items []canvas.TodoItem) error {
	v, err := g.View("dashboard")
	if err != nil {
		return err
	}

	firstRender := a.todo == nil
	a.todo = items

	visible := filterTodo(items, a.filterQuery, a.courseName)
	a.visibleTodo = visible
	a.titles["dashboard"] = countTitle("To-do", len(visible), len(items))

	v.Clear()
	if firstRender {
		v.SetOrigin(0, 0)
		v.SetCursor(0, 0)
	}

	if len(visible) == 0 {
		if len(items) == 0 {
			fmt.Fprintln(v, "nothing due — you're all caught up")
		} else {
			fmt.Fprintln(v, "no matches")
		}
		return nil
	}

	rows := make([][]string, len(visible))
	for i, item := range visible {
		due := iconNoDueDate
		if item.Assignment.DueAt != nil {
			due = formatDueRelative(*item.Assignment.DueAt)
		}
		rows[i] = []string{statusFor(*item.Assignment).tag, due, item.Assignment.Name}
	}
	for i, line := range alignRows(rows) {
		fmt.Fprintln(v, colorize(statusFor(*visible[i].Assignment).color, line))
	}
	return a.syncDetail(g, "dashboard")
}

// loadCourses fetches the student's active courses in the background,
// updates the on-disk cache on success, and falls back to whatever is
// already on screen (cached data) on failure.
func (a *App) loadCourses() {
	if a.syncing {
		return
	}
	a.syncing = true

	go func() {
		courses, err := a.client.ListCourses()

		a.g.Update(func(g *gocui.Gui) error {
			a.syncing = false

			if err != nil {
				a.syncErr = err
				if len(a.cache.Courses) == 0 {
					if v, verr := g.View("courses"); verr == nil {
						v.Clear()
						fmt.Fprintf(v, "error loading courses: %v", err)
					}
				}
				return a.refreshStatus(g)
			}

			a.syncErr = nil
			a.lastSynced = time.Now()

			a.cache.Courses = courses
			cache.Save(a.cache)

			if err := a.renderCourses(g, courses); err != nil {
				return err
			}
			return a.refreshStatus(g)
		})
	}()
}

// loadAssignments fetches a course's assignments in the background and
// updates the on-disk cache on success. On failure, cached data (if any) is
// left on screen rather than being replaced with an error.
func (a *App) loadAssignments(courseID int) {
	go func() {
		assignments, err := a.client.ListAssignments(courseID)

		a.g.Update(func(g *gocui.Gui) error {
			if err != nil {
				if _, ok := a.cache.Assignments[courseID]; !ok {
					if v, verr := g.View("assignments"); verr == nil {
						v.Clear()
						fmt.Fprintf(v, "error loading assignments: %v", err)
					}
				}
				return nil
			}

			a.cache.Assignments[courseID] = assignments
			cache.Save(a.cache)

			return a.renderAssignments(g, assignments)
		})
	}()
}

// loadTodo fetches the merged cross-course to-do list in the background and
// updates the on-disk cache on success. Items without an assignment (e.g.
// grading todos, which shouldn't appear for a student account anyway) are
// dropped so list-index-to-item mapping stays exact for cursor/selection.
func (a *App) loadTodo() {
	go func() {
		items, err := a.client.ListTodo()

		if err == nil {
			filtered := items[:0]
			for _, item := range items {
				if item.Assignment != nil {
					filtered = append(filtered, item)
				}
			}
			items = filtered
		}

		a.g.Update(func(g *gocui.Gui) error {
			if err != nil {
				if len(a.cache.Todo) == 0 {
					if v, verr := g.View("dashboard"); verr == nil {
						v.Clear()
						fmt.Fprintf(v, "error loading to-do: %v", err)
					}
				}
				return nil
			}

			a.cache.Todo = items
			cache.Save(a.cache)

			return a.renderTodo(g, items)
		})
	}()
}

// findCourse looks up a course by Canvas ID in the full (unfiltered) list.
func (a *App) findCourse(id int) (canvas.Course, bool) {
	for _, c := range a.courses {
		if c.ID == id {
			return c, true
		}
	}
	return canvas.Course{}, false
}

// sync refreshes courses, the to-do dashboard, and — if a course is
// currently selected — its assignments too. Triggered on startup and on the
// 's' keybinding.
func (a *App) sync(g *gocui.Gui) error {
	a.loadCourses()
	a.loadTodo()

	if a.selectedCourseID != 0 {
		a.loadAssignments(a.selectedCourseID)
	}

	return a.refreshStatus(g)
}
