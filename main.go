package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/oarfaria/lazycanvas/internal/config"
	"github.com/oarfaria/lazycanvas/internal/ui"
)

func main() {
	path, err := config.ResolvePath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	cfg, err := config.Load(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	// cfg is nil here only when config.yml doesn't exist yet — ui.Run
	// shows a first-run setup screen in that case instead of failing.
	if err := ui.Run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
