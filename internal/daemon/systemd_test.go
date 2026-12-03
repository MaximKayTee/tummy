package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnitQuotes(t *testing.T) {
	u := Unit([]string{"/opt/my tools/tummy", "--home", `/h/100%$x"y\z`, "serve"})
	want := `ExecStart="/opt/my tools/tummy" "--home" "/h/100%%$$x\"y\\z" "serve"`
	if !strings.Contains(u, want+"\n") {
		t.Fatalf("unit:\n%s\nwant line:\n%s", u, want)
	}
}

func TestReplaces(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cmd := []string{"/usr/bin/tummy", "serve"}
	if Replaces(cmd) {
		t.Fatal("no unit file")
	}
	path, err := UnitPath()
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, []byte(Unit(cmd)), 0o644)
	if Replaces(cmd) {
		t.Error("the same unit")
	}
	if !Replaces([]string{"/opt/tummy", "serve"}) {
		t.Error("another unit")
	}
}
