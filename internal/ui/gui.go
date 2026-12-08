package ui

import (
	"time"

	"github.com/oarfaria/lazycanvas/internal/cache"
	"github.com/oarfaria/lazycanvas/internal/canvas"
	"github.com/oarfaria/lazycanvas/internal/config"

	"github.com/jesseduffield/gocui"
)

// viewOrder defines the Tab/1-4 focus-cycling order for the four content
// panels — Courses(1), Assignments(2), To-do(3), then Detail last as
// panel 4, matching lazygit's own convention of numbering the side panels
// before the large main panel.
var viewOrder = []string{"courses", "assignments", "dashboard", "detail"}

type App struct {
	g      *gocui.Gui
	client *canvas.Client

	focused int
	titles  map[string]string

	// hasInteracted is set by markInteracted on the first row-selection
	// action — see refreshHighlight in status.go.
	hasInteracted bool

	cache *cache.Data

	// courses/assignments/todo are the full, unfiltered data from the last
	// sync — the source of truth. visible* are what's actually on screen
	// after a filter is applied (identical to the full list when no filter
	// is active); every cursor/selection lookup indexes into visible*, never
	// the full list, so filtering can never desync from what's displayed.
	courses     []canvas.Course
	assignments []canvas.Assignment
	todo        []canvas.TodoItem

	visibleCourses     []canvas.Course
	visibleAssignments []canvas.Assignment
	visibleTodo        []canvas.TodoItem

	// selectedCourseID (0 = none) tracks the selected course by Canvas ID,
	// not by index into courses/visibleCourses — an index would silently
	// point at the wrong course after courses gets filtered.
	selectedCourseID int

	// filterQuery is one shared filter applied to Courses, Assignments, and
	// To-do simultaneously — not per-panel. filterOpen is whether the input
	// is currently being edited; filterReturnTo is which view to restore
	// focus to once it closes.
	filterQuery    string
	filterOpen     bool
	filterReturnTo string

	syncing    bool
	lastSynced time.Time
	syncErr    error

	message string

	// activeModal is "" (none) or the name of whichever overlay currently
	// owns the screen and the footer's keybinding legend (see the
	// footerHints and quit switches in status.go/keybindings.go for the
	// full set of values).
	activeModal string

	// Course Files modal state: which course it's for, the fetched list,
	// and which indices are checked for download.
	filesCourseID   int
	filesCourseName string
	files           []canvas.File
	filesChecked    map[int]bool

	// needsSetup is true when there was no config.yml on launch — layout's
	// first pass opens the setup modal instead of focusing a normal panel.
	needsSetup bool
}

func newTitles() map[string]string {
	return map[string]string{
		"courses":     "Courses",
		"assignments": "Assignments",
		"dashboard":   "To-do",
		"detail":      "Detail",
	}
}

// Run starts the gocui shell and blocks until the user quits. cfg is nil
// when config.yml doesn't exist yet — the app then opens a first-run setup
// modal instead of syncing, and only builds the Canvas client once setup
// completes.
func Run(cfg *config.Config) error {
	g, err := gocui.NewGui(gocui.NewGuiOpts{})
	if err != nil {
		return err
	}
	defer g.Close()

	cached, err := cache.Load()
	if err != nil {
		cached = cache.New()
	}

	app := &App{
		g:       g,
		titles:  newTitles(),
		cache:   cached,
		courses: cached.Courses,
		todo:    cached.Todo,
	}

	g.Cursor = false
	g.SelBgColor = gocui.ColorGreen
	g.SelFgColor = gocui.ColorBlack

	g.SetManagerFunc(app.layout)

	if err := app.keybindings(); err != nil {
		return err
	}

	if cfg != nil {
		app.client = canvas.NewClient(cfg.Instructure.URL, cfg.Instructure.AccessToken)
		app.loadCourses()
		app.loadTodo()
	} else {
		app.needsSetup = true
	}

	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		return err
	}

	return nil
}
