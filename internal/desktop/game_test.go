package desktop

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/angelospanag/goggles/internal/gog/contentsystem"
	"github.com/angelospanag/goggles/internal/gog/gogtest"
	"github.com/angelospanag/goggles/internal/install"
	"github.com/angelospanag/goggles/internal/linux"
	"github.com/angelospanag/goggles/internal/manifest"
)

// GOG can rename the folder a newer build installs to: the page must find the game where it is.
func TestAnInstalledGameIsFoundWhereItIs(t *testing.T) {
	lib := install.Library{Root: t.TempDir()}
	installed := filepath.Join(lib.Root, "Old Name")
	if err := os.MkdirAll(installed, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(installed, "goggame-7.info"),
		[]byte(`{"gameId": "7", "buildId": "1"}`),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name string
		id   int64
		b    manifest.Build
		want string
	}{
		{
			"installed",
			7,
			manifest.Build{InstallDirectory: "New Name", Platform: "windows"},
			installed,
		},
		{
			"not installed",
			8,
			manifest.Build{InstallDirectory: "Other", Platform: "windows"},
			filepath.Join(lib.Root, "Other"),
		},
		{
			"never one version over the other",
			7,
			manifest.Build{InstallDirectory: "New Name - Linux", Platform: linux.Platform},
			filepath.Join(lib.Root, "New Name - Linux"),
		},
	} {
		if got, err := installPath(lib, tt.id, tt.b); err != nil || got != tt.want {
			t.Errorf("%s: %q, %v; want %q", tt.name, got, err, tt.want)
		}
	}
}

// Verifying fetches the build that is installed, not the newest: that would be an update that
// leaves behind what it drops.
func TestRepairingFetchesTheInstalledBuild(t *testing.T) {
	dir := t.TempDir()
	marker := func(build string) {
		if err := os.WriteFile(
			filepath.Join(dir, "goggame-7.info"),
			[]byte(`{"gameId": "7", "buildId": "`+build+`"}`),
			0o600,
		); err != nil {
			t.Fatal(err)
		}
	}
	tr := &gogtest.Transport{Respond: func(req *http.Request, _ int) *http.Response {
		if req.URL.Host == "content-system.gog.com" {
			return gogtest.JSON(200, `{"items": [
  {"build_id": "2", "branch": null, "generation": 2, "link": "https://cdn.test/meta/2"},
  {"build_id": "1", "branch": null, "generation": 2, "link": "https://cdn.test/meta/1"}]}`)
		}
		return gogtest.JSON(200, `{"version": 2, "installDirectory": "Game", "depots": []}`)
	}}
	r := &manifest.Resolver{
		Builds: contentsystem.New(tr.Client()),
		CDN:    contentsystem.NewCDN(tr.Client()),
	}
	newest := manifest.Build{ID: "2", InstallDirectory: "Game"}
	opts := manifest.Options{OS: "windows"}

	marker("1")
	if b, err := repairBuild(t.Context(), r, 7, opts, newest, dir); err != nil || b.ID != "1" {
		t.Errorf("an older install repairs with %q, %v", b.ID, err)
	}
	marker("2")
	asked := tr.Calls()
	if b, err := repairBuild(t.Context(), r, 7, opts, newest, dir); err != nil || b.ID != "2" ||
		tr.Calls() != asked {
		t.Errorf("an up-to-date install repairs with %q, %v, after %d requests",
			b.ID, err, tr.Calls()-asked)
	}
	// A build GOG no longer offers cannot be verified, and the newest is an update, not a repair.
	marker("0")
	if b, err := repairBuild(t.Context(), r, 7, opts, newest, dir); !errors.Is(err, errBuildGone) {
		t.Errorf("an unlisted build repairs with %q, %v", b.ID, err)
	}
}
