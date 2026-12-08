package ui

import (
	"strings"
	"testing"

	"github.com/oarfaria/lazycanvas/internal/canvas"
)

func ptr[T any](v T) *T { return &v }

func TestGradeLine(t *testing.T) {
	notGraded := canvas.CourseGrade{
		Enrollments: []canvas.Enrollment{
			{Type: "student"},
		},
	}
	if got := gradeLine(notGraded); !strings.Contains(got, iconNotGraded) {
		t.Errorf("nil score => %q, want it to contain the not-graded-yet icon", got)
	}

	scoreOnly := canvas.CourseGrade{
		Enrollments: []canvas.Enrollment{
			{Type: "student", ComputedCurrentScore: ptr(87.5)},
		},
	}
	if got := gradeLine(scoreOnly); !strings.Contains(got, "87.5%") {
		t.Errorf("score only => %q, want it to contain 87.5%%", got)
	}

	withLetter := canvas.CourseGrade{
		Enrollments: []canvas.Enrollment{
			{Type: "student", ComputedCurrentScore: ptr(92.0), ComputedCurrentLetterGrade: ptr("A-")},
		},
	}
	if got := gradeLine(withLetter); !strings.Contains(got, "92.0%") || !strings.Contains(got, "A-") {
		t.Errorf("score+letter => %q, want both 92.0%% and A-", got)
	}

	noEnrollment := canvas.CourseGrade{}
	if got := gradeLine(noEnrollment); !strings.Contains(got, iconNotGraded) {
		t.Errorf("no enrollment at all => %q, want it to contain the not-graded-yet icon", got)
	}
}
