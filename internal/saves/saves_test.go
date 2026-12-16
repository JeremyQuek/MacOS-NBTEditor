package saves

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"nbtexplorer/internal/nbt"
)

func makeWorld(t *testing.T, dir, levelName string, lastPlayed int64) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "playerdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(dir, "region"), 0o755)
	root := &nbt.Compound{Entries: []nbt.Entry{{Name: "Data", Tag: &nbt.Compound{Entries: []nbt.Entry{
		{Name: "LevelName", Tag: nbt.String(levelName)},
		{Name: "LastPlayed", Tag: nbt.Long(lastPlayed)},
		{Name: "GameType", Tag: nbt.Int(1)},
	}}}}}
	data, _ := nbt.WriteFile(&nbt.Document{Root: root, Compression: nbt.Gzip})
	os.WriteFile(filepath.Join(dir, "level.dat"), data, 0o644)
	os.WriteFile(filepath.Join(dir, "playerdata", "abc.dat"), data, 0o644)
	os.WriteFile(filepath.Join(dir, "region", "skip.dat"), data, 0o644)
	os.WriteFile(filepath.Join(dir, "session.lock"), nil, 0o644)
	return dir
}

func TestScanLayouts(t *testing.T) {
	home := t.TempDir()
	vanilla := filepath.Join(home, "Library", "Application Support", "minecraft")
	prism := filepath.Join(home, "Library", "Application Support", "PrismLauncher", "instances")
	curse := filepath.Join(home, "Documents", "curseforge", "minecraft", "Instances")
	modrinth := filepath.Join(home, "Library", "Application Support", "ModrinthApp", "profiles")

	makeWorld(t, filepath.Join(vanilla, "saves", "Old"), "Old World", 100)
	makeWorld(t, filepath.Join(vanilla, "saves", "New"), "New World", 200)
	makeWorld(t, filepath.Join(prism, "Fabric 1.21", ".minecraft", "saves", "P"), "Prism World", 1)
	makeWorld(t, filepath.Join(curse, "All the Mods", "saves", "C"), "Curse World", 1)
	makeWorld(t, filepath.Join(modrinth, "Survival", "saves", "M"), "Modrinth World", 1)

	if got := len(Detect(home)); got != 4 {
		t.Errorf("Detect found %d launchers, want 4", got)
	}

	cases := []struct {
		folder, instance, first string
	}{
		{vanilla, "Minecraft", "New World"},
		{filepath.Join(vanilla, "saves"), "Minecraft", "New World"},
		{filepath.Join(prism, "Fabric 1.21"), "Fabric 1.21", "Prism World"},
		{prism, "Fabric 1.21", "Prism World"},
		{filepath.Dir(prism), "Fabric 1.21", "Prism World"}, // PrismLauncher/
		{filepath.Join(curse, "All the Mods"), "All the Mods", "Curse World"},
		{modrinth, "Survival", "Modrinth World"},
		{filepath.Join(modrinth, "Survival", "saves", "M"), "Survival", "Modrinth World"},
	}
	for _, c := range cases {
		groups, err := Scan(c.folder)
		if err != nil {
			t.Fatalf("%s: %v", c.folder, err)
		}
		if len(groups) != 1 || groups[0].Instance != c.instance || groups[0].Worlds[0].Name != c.first {
			t.Errorf("Scan(%s) = %+v", c.folder, groups)
		}
	}

	w := readWorld(filepath.Join(vanilla, "saves", "New"))
	if w.Mode != "Creative" || w.LastPlayed != 200 {
		t.Errorf("level data not read: %+v", w)
	}
	if len(w.Files) != 2 || w.Files[0].Rel != "level.dat" || w.Files[1].Rel != "playerdata/abc.dat" {
		t.Errorf("files = %+v", w.Files)
	}
	if got := WorldOf(filepath.Join(w.Path, "playerdata", "abc.dat")); got != w.Path {
		t.Errorf("WorldOf = %q", got)
	}
}

func TestInUse(t *testing.T) {
	dir := makeWorld(t, filepath.Join(t.TempDir(), "W"), "W", 0)
	if InUse(dir) {
		t.Fatal("unlocked world reported in use")
	}

	// Our own locks are invisible to F_GETLK, so hold the lock from a child
	// process, the way Minecraft would.
	cmd := exec.Command(os.Args[0], "-test.run=^TestHoldLock$")
	cmd.Env = append(os.Environ(), "HOLD_LOCK="+dir)
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	line, _ := bufio.NewReader(out).ReadString('\n')
	if line != "locked\n" {
		t.Fatalf("child said %q", line)
	}
	if !InUse(dir) {
		t.Fatal("locked world not reported in use")
	}
}

// TestHoldLock is the child process for TestInUse.
func TestHoldLock(t *testing.T) {
	dir := os.Getenv("HOLD_LOCK")
	if dir == "" {
		t.Skip("helper for TestInUse")
	}
	f, err := os.OpenFile(filepath.Join(dir, "session.lock"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	lk := syscall.Flock_t{Type: syscall.F_WRLCK}
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &lk); err != nil {
		t.Fatal(err)
	}
	os.Stdout.WriteString("locked\n")
	time.Sleep(time.Minute)
}
