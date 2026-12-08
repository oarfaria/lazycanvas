package ui

import (
	"testing"

	"github.com/oarfaria/lazycanvas/internal/canvas"
)

func TestFilterCourses(t *testing.T) {
	courses := []canvas.Course{
		{ID: 1, Name: "Arquitetura de Software"},
		{ID: 2, Name: "Teoria dos Grafos"},
		{ID: 3, Name: "arquitetura de sistemas"},
	}

	got := filterCourses(courses, "arquitetura")
	if len(got) != 2 {
		t.Fatalf("got %d matches, want 2 (case-insensitive substring match): %+v", len(got), got)
	}

	if got := filterCourses(courses, ""); len(got) != len(courses) {
		t.Fatalf("empty query should return all courses, got %d want %d", len(got), len(courses))
	}

	if got := filterCourses(courses, "nonexistent"); len(got) != 0 {
		t.Fatalf("got %d matches for a query that should match nothing", len(got))
	}
}

func TestFilterTodoMatchesAssignmentOrCourseName(t *testing.T) {
	items := []canvas.TodoItem{
		{CourseID: 1, Assignment: &canvas.Assignment{Name: "Lista I"}},
		{CourseID: 2, Assignment: &canvas.Assignment{Name: "Prova II"}},
	}
	courseName := func(id int) string {
		if id == 1 {
			return "Arquitetura de Software"
		}
		return "Grafos"
	}

	if got := filterTodo(items, "lista", courseName); len(got) != 1 {
		t.Fatalf("filtering by assignment name: got %d, want 1", len(got))
	}
	if got := filterTodo(items, "arquitetura", courseName); len(got) != 1 {
		t.Fatalf("filtering by course name: got %d, want 1", len(got))
	}
	if got := filterTodo(items, "", courseName); len(got) != len(items) {
		t.Fatalf("empty query should return all items, got %d want %d", len(got), len(items))
	}
}
