package desktop

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func TestTheQueueComesBackInOrder(t *testing.T) {
	q := queueFile{path: filepath.Join(t.TempDir(), "nested", "downloads.json")}
	if len(q.load()) != 0 {
		t.Error("no file is not an empty queue")
	}
	entry := func(id int64, paused bool) savedJob {
		e := savedJob{
			ProductID: id,
			Title:     "Game",
			OS:        "osx",
			BuildID:   "build-" + strconv.FormatInt(id, 10),
			Path:      "/Games/x",
			Paused:    paused,
		}
		if id == 2 {
			e.RemoveAfter = []string{"old.dll"}
		}
		return e
	}
	if err := q.save([]savedJob{entry(3, false), entry(1, true), entry(2, false)}); err != nil {
		t.Fatal(err)
	}
	got := q.load()
	if len(got) != 3 || got[0].ProductID != 3 || got[0].BuildID != "build-3" || !got[1].Paused ||
		!slices.Equal(got[2].RemoveAfter, []string{"old.dll"}) {
		t.Errorf("queue %+v", got)
	}
	if err := os.WriteFile(q.path, []byte("[{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if len(q.load()) != 0 {
		t.Error("a broken file is not an empty queue")
	}
}
