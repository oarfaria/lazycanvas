package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/oarfaria/lazycanvas/internal/canvas"
)

// ANSI SGR codes — gocui's views parse these out of written content, so a
// single line can mix colors (e.g. a red "overdue" assignment next to a
// plain one), the way lazygit colors file-status letters inline.
const (
	ansiReset     = "\x1b[0m"
	ansiBold      = "\x1b[1m"
	ansiDim       = "\x1b[2m"
	ansiGreen     = "\x1b[32m"
	ansiGreenBold = "\x1b[1;32m"
	ansiRed       = "\x1b[31m"
	ansiYellow    = "\x1b[33m"
)

const dueSoonWindow = 72 * time.Hour

// Nerd Font checkbox glyphs (Font Awesome codepoints) for the Course
// Files modal — same family as the status icons above.
const (
	iconCheckboxEmpty   = "" // square-o
	iconCheckboxChecked = "" // check-square-o
)

// Nerd Font glyphs (Font Awesome codepoints) for the status column — requires
// a patched Nerd Font in the terminal; renders as tofu/boxes without one.
const (
	iconDone      = "" // check-circle
	iconOverdue   = "" // exclamation-circle
	iconMissing   = "" // times-circle
	iconDueSoon   = "" // clock-o
	iconNoDueDate = "" // calendar-o (outline, neutral -- not a warning)
	iconNotGraded = "" // minus-circle (outline-ish, neutral -- not graded yet)
)

// assignmentStatus is a color plus a short icon tag describing the same
// judgment — the tag exists so status is legible without relying on color
// alone (a colorblind-friendly redundant signal, and it doubles as an
// aligned table column). Computed together so the two can never drift apart.
type assignmentStatus struct {
	color string
	tag   string
}

// statusFor picks an assignment's status the way lazygit colors file/commit
// status: done once it's handled, overdue/missing in red, due-soon in
// yellow, and untagged otherwise.
func statusFor(asn canvas.Assignment) assignmentStatus {
	if asn.Submission != nil {
		switch asn.Submission.WorkflowState {
		case "submitted", "graded":
			return assignmentStatus{ansiGreen, iconDone}
		}
		if asn.Submission.Missing {
			return assignmentStatus{ansiRed, iconMissing}
		}
	}

	if asn.DueAt != nil {
		if due, err := time.Parse(time.RFC3339, *asn.DueAt); err == nil {
			switch {
			case due.Before(time.Now()):
				return assignmentStatus{ansiRed, iconOverdue}
			case due.Before(time.Now().Add(dueSoonWindow)):
				return assignmentStatus{ansiYellow, iconDueSoon}
			}
		}
	}

	return assignmentStatus{"", ""}
}

func colorize(color, s string) string {
	if color == "" {
		return s
	}
	return color + s + ansiReset
}

// submissionStatus describes an assignment's submission state in the same
// terms statusFor uses to color it.
func submissionStatus(asn canvas.Assignment) string {
	s := asn.Submission
	if s == nil {
		return "not submitted"
	}

	switch s.WorkflowState {
	case "graded":
		if s.Score != nil {
			return fmt.Sprintf("graded (%.1f/%.1f)", *s.Score, asn.PointsPossible)
		}
		return "graded"
	case "submitted":
		if s.Late {
			return "submitted late"
		}
		return "submitted, awaiting grade"
	}

	if s.Missing {
		return "missing"
	}
	return "not submitted"
}

type keyHint struct{ key, desc string }

// formatHints renders a keybinding legend lazygit-style: each key bold
// green, its description in the default color. Which hints apply is
// context-dependent (see App.footerHints), not fixed here.
func formatHints(hints []keyHint) string {
	parts := make([]string, len(hints))
	for i, h := range hints {
		parts[i] = ansiGreenBold + h.key + ansiReset + " " + h.desc
	}
	return " " + strings.Join(parts, "   ")
}
