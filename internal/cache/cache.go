package cache

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/oarfaria/lazycanvas/internal/canvas"
)

// Data is the on-disk cache of the last successful sync, so the app has
// something to show immediately on launch without waiting on the network.
type Data struct {
	Courses     []canvas.Course             `json:"courses"`
	Assignments map[int][]canvas.Assignment `json:"assignments"`
	Todo        []canvas.TodoItem           `json:"todo"`
}

func New() *Data {
	return &Data{Assignments: map[int][]canvas.Assignment{}}
}

// path lives under os.UserConfigDir(), not UserCacheDir() — same directory
// as config.yml (see config.DefaultPath), so everything the app writes is
// in one place instead of split across ~/.config and ~/.cache.
func path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lazycanvas", "cache.json"), nil
}

// Load reads the cache from disk. A missing file is not an error — it just
// means there's nothing cached yet.
func Load() (*Data, error) {
	p, err := path()
	if err != nil {
		return nil, err
	}

	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return New(), nil
		}
		return nil, err
	}

	d := New()
	if err := json.Unmarshal(b, d); err != nil {
		return nil, err
	}
	if d.Assignments == nil {
		d.Assignments = map[int][]canvas.Assignment{}
	}

	return d, nil
}

func Save(d *Data) error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}

	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(p, b, 0o644)
}
