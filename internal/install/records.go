package install

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/angelospanag/goggles/internal/atomicfile"
)

// Unfinished records installs and updates that have not completed.
//
// Files are sized up front and the marker arrives early, so an interrupted download looks
// installed. Mark before the first byte, and Clear once everything is done, removals included.
type Unfinished struct {
	path string
	mu   sync.Mutex
}

// NewUnfinished returns the record kept at path.
func NewUnfinished(path string) *Unfinished { return &Unfinished{path: path} }

// Mark records that the install of productID at dir has started.
func (u *Unfinished) Mark(productID int64, dir string) error {
	return u.update(func(m map[int64]string) { m[productID] = clean(dir) })
}

// Clear records that productID's install has completed.
func (u *Unfinished) Clear(productID int64) error {
	return u.update(func(m map[int64]string) { delete(m, productID) })
}

// Has reports whether the install of productID at dir started and never completed.
func (u *Unfinished) Has(productID int64, dir string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	p, ok := u.load()[productID]
	return ok && p == clean(dir)
}

func (u *Unfinished) update(change func(map[int64]string)) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	m := u.load()
	change(m)
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("install: %w", err)
	}
	return atomicfile.Write(u.path, data)
}

func (u *Unfinished) load() map[int64]string {
	data, err := os.ReadFile(u.path)
	if err != nil {
		return map[int64]string{}
	}
	var m map[int64]string
	if err := json.Unmarshal(data, &m); err != nil || m == nil {
		return map[int64]string{}
	}
	return m
}

func clean(dir string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return filepath.Clean(dir)
}
