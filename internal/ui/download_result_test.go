package ui

import (
	"strings"
	"testing"

	"github.com/oarfaria/lazycanvas/internal/canvas"
)

func TestShowDownloadResultOpensPopupWhenScreenIsFree(t *testing.T) {
	g := newHeadlessGui(t)
	a := &App{g: g, titles: newTitles()}

	items := []downloadItem{
		{file: canvas.File{DisplayName: "a.pdf"}, state: downloadDone},
		{file: canvas.File{DisplayName: "b.pdf"}, state: downloadFailed, errMsg: "network error"},
	}

	if err := a.showDownloadResult(g, "/home/user/My Course", 1, 0, items, []string{"b.pdf: network error"}); err != nil {
		t.Fatalf("showDownloadResult: %v", err)
	}

	if a.activeModal != "download-result" {
		t.Errorf("activeModal = %q, want \"download-result\"", a.activeModal)
	}
	v, err := g.View(downloadResultModalName)
	if err != nil {
		t.Fatalf("popup view missing: %v", err)
	}
	if g.CurrentView() != v {
		t.Error("popup should be the focused view")
	}
	if !strings.Contains(v.Title, "errors") {
		t.Errorf("title = %q, want it to mention errors since one file failed", v.Title)
	}

	content := v.Buffer()
	if !strings.Contains(content, "/home/user/My Course") {
		t.Error("popup content should show the destination path")
	}
	if !strings.Contains(content, "a.pdf") || !strings.Contains(content, "b.pdf") {
		t.Error("popup content should list every file")
	}
	if !strings.Contains(content, "network error") {
		t.Error("popup content should show the failure reason")
	}
}

func TestShowDownloadResultDoesNotInterruptAnotherModal(t *testing.T) {
	g := newHeadlessGui(t)
	a := &App{g: g, titles: newTitles(), activeModal: "help"}

	items := []downloadItem{{file: canvas.File{DisplayName: "a.pdf"}, state: downloadDone}}

	if err := a.showDownloadResult(g, "/home/user/Course", 1, 0, items, nil); err != nil {
		t.Fatalf("showDownloadResult: %v", err)
	}

	if a.activeModal != "help" {
		t.Errorf("activeModal = %q, want it left as \"help\" (must not steal focus)", a.activeModal)
	}
	if _, err := g.View(downloadResultModalName); err == nil {
		t.Error("popup should not have been created while another modal owns the screen")
	}
	if a.message == "" || !strings.Contains(a.message, "/home/user/Course") {
		t.Errorf("message = %q, want a fallback footer message with the path", a.message)
	}
}

func TestCloseDownloadResultModal(t *testing.T) {
	g := newHeadlessGui(t)
	a := &App{g: g, titles: newTitles()}

	items := []downloadItem{{file: canvas.File{DisplayName: "a.pdf"}, state: downloadDone}}
	if err := a.showDownloadResult(g, "/tmp/x", 1, 0, items, nil); err != nil {
		t.Fatalf("showDownloadResult: %v", err)
	}

	if err := a.closeDownloadResultModal(g, nil); err != nil {
		t.Fatalf("closeDownloadResultModal: %v", err)
	}

	if a.activeModal != "" {
		t.Errorf("activeModal = %q, want \"\" after closing", a.activeModal)
	}
	if _, err := g.View(downloadResultModalName); err == nil {
		t.Error("popup view should be gone after closing")
	}
}
