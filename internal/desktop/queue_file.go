package desktop

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/angelospanag/goggles/internal/atomicfile"
)

// savedJob is a download waiting, paused or running, as it is kept across restarts.
type savedJob struct {
	ProductID int64  `json:"productId"`
	Title     string `json:"title"`
	// OS is the platform of the build: windows, osx or linux.
	OS string `json:"os"`
	// BuildID is the exact build, so a restart resumes what was started.
	BuildID string `json:"buildId"`
	Path    string `json:"installPath"`
	// RemoveAfter are the files an update drops, deleted once it completes.
	RemoveAfter []string `json:"removeAfter,omitempty"`
	// Paused is set when the user paused it, rather than it waiting its turn.
	Paused bool `json:"isPaused,omitempty"`
}

// queueFile keeps the download queue, in order, in the file at path.
type queueFile struct {
	path string
}

// load returns the queue, first to download first; empty if it cannot be read.
func (q queueFile) load() []savedJob {
	data, err := os.ReadFile(q.path)
	if err != nil {
		return nil
	}
	var queue []savedJob
	if err := json.Unmarshal(data, &queue); err != nil {
		return nil
	}
	return queue
}

// save replaces the stored queue.
func (q queueFile) save(queue []savedJob) error {
	data, err := json.MarshalIndent(queue, "", "  ")
	if err != nil {
		return fmt.Errorf("saving the queue: %w", err)
	}
	return atomicfile.Write(q.path, data)
}
