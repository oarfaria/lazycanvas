package ui

import (
	"fmt"

	"github.com/oarfaria/lazycanvas/internal/canvas"

	"github.com/jesseduffield/gocui"
)

func (a *App) courseName(id int) string {
	for _, c := range a.courses {
		if c.ID == id {
			return c.Name
		}
	}
	return fmt.Sprintf("course %d", id)
}

func (a *App) renderAssignmentDetail(g *gocui.Gui, courseName string, asn canvas.Assignment) error {
	v, err := g.View("detail")
	if err != nil {
		return err
	}

	due := "no due date"
	if asn.DueAt != nil {
		due = formatDue(*asn.DueAt)
	}

	points := "—"
	if asn.PointsPossible > 0 {
		points = fmt.Sprintf("%.1f", asn.PointsPossible)
	}

	v.Clear()
	v.SetOrigin(0, 0)
	v.SetCursor(0, 0)

	fmt.Fprintf(v, "%s\n\n", colorize(ansiBold, asn.Name))
	fmt.Fprintf(v, "%s%s\n", colorize(ansiDim, "Course:  "), courseName)
	fmt.Fprintf(v, "%s%s\n", colorize(ansiDim, "Due:     "), due)
	fmt.Fprintf(v, "%s%s\n", colorize(ansiDim, "Points:  "), points)
	fmt.Fprintf(v, "%s%s\n", colorize(ansiDim, "Status:  "), colorize(statusFor(asn).color, submissionStatus(asn)))

	if desc := stripHTML(asn.Description); desc != "" {
		fmt.Fprintf(v, "\n%s\n", desc)
	}

	return nil
}

// syncDetail refreshes the "detail" panel to match whatever row is currently
// selected in the given view. A no-op for views that don't drive Detail
// (courses) or when nothing is selected yet, and — before the user's first
// interaction — a no-op entirely, so Detail keeps showing its startup splash
// instead of being silently overwritten the moment cached data loads.
func (a *App) syncDetail(g *gocui.Gui, viewName string) error {
	if !a.hasInteracted {
		return nil
	}

	switch viewName {
	case "assignments":
		course, ok := a.findCourse(a.selectedCourseID)
		if !ok {
			return nil
		}
		v, err := g.View("assignments")
		if err != nil {
			return err
		}
		idx := selectedIndex(v)
		if idx < 0 || idx >= len(a.visibleAssignments) {
			return nil
		}
		return a.renderAssignmentDetail(g, course.Name, a.visibleAssignments[idx])

	case "dashboard":
		v, err := g.View("dashboard")
		if err != nil {
			return err
		}
		idx := selectedIndex(v)
		if idx < 0 || idx >= len(a.visibleTodo) {
			return nil
		}
		item := a.visibleTodo[idx]
		return a.renderAssignmentDetail(g, a.courseName(item.CourseID), *item.Assignment)

	default:
		return nil
	}
}

// selectedIndex returns the absolute row index (origin + cursor) currently
// selected in a scrollable list view.
func selectedIndex(v *gocui.View) int {
	_, cy := v.Cursor()
	_, oy := v.Origin()
	return oy + cy
}
