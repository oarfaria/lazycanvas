package ui

import (
	"errors"
	"testing"

	"github.com/oarfaria/lazycanvas/internal/canvas"
)

func TestFilesErrorMessage(t *testing.T) {
	forbidden := &canvas.StatusError{Code: 403, Status: "403 Forbidden", Body: `{"status":"unauthorized"}`}
	if got := filesErrorMessage(forbidden); got != "no files available for this course" {
		t.Errorf("403 => %q, want the friendly message (not the raw status/body)", got)
	}

	notFound := &canvas.StatusError{Code: 404, Status: "404 Not Found"}
	if got := filesErrorMessage(notFound); got != "no files available for this course" {
		t.Errorf("404 => %q, want the friendly message", got)
	}

	serverErr := &canvas.StatusError{Code: 500, Status: "500 Internal Server Error"}
	if got := filesErrorMessage(serverErr); got == "no files available for this course" {
		t.Errorf("500 should not be reported as the friendly \"no files\" message: %q", got)
	}

	if got := filesErrorMessage(errors.New("boom")); got == "no files available for this course" {
		t.Errorf("a non-StatusError should not be reported as the friendly \"no files\" message: %q", got)
	}
}

func TestSanitizeFilename(t *testing.T) {
	cases := map[string]string{
		"notes.pdf":              "notes.pdf",
		"../../etc/passwd":       "..-..-etc-passwd",
		"/etc/passwd":            "-etc-passwd",
		"a/b/c.txt":              "a-b-c.txt",
		"..":                     "",
		".":                      "",
		"  spaced.pdf  ":         "spaced.pdf",
		"weird\\windows\\path.x": "weird-windows-path.x",
		// The actual bug report: a real course name containing a term like
		// "2026/2" must keep the whole name, not truncate to "2".
		"Arquitetura de Software - 2026/2": "Arquitetura de Software - 2026-2",
	}

	for input, want := range cases {
		if got := sanitizeFilename(input); got != want {
			t.Errorf("sanitizeFilename(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestHumanizeSize(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "0 B"},
		{500, "500 B"},
		{1024, "1.0 KB"},
		{20051968, "19.1 MB"},
	}

	for _, c := range cases {
		if got := humanizeSize(c.n); got != c.want {
			t.Errorf("humanizeSize(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
