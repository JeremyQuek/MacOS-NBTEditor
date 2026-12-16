package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"nbtexplorer/internal/nbt"
)

func writeLevel(t *testing.T, dir string, value int32, perm os.FileMode) string {
	t.Helper()
	root := &nbt.Compound{Entries: []nbt.Entry{{Name: "Data", Tag: &nbt.Compound{Entries: []nbt.Entry{
		{Name: "Value", Tag: nbt.Int(value)},
	}}}}}
	data, err := nbt.WriteFile(&nbt.Document{Root: root, Compression: nbt.Gzip})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "level.dat")
	if err := os.WriteFile(path, data, perm); err != nil {
		t.Fatal(err)
	}
	return path
}

func valueOf(t *testing.T, path string) nbt.Tag {
	t.Helper()
	f, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return f.Doc.Root.(*nbt.Compound).Get("Data").(*nbt.Compound).Get("Value")
}

func TestSaveBacksUpAndReplaces(t *testing.T) {
	world := filepath.Join(t.TempDir(), "My World")
	os.Mkdir(world, 0o755)
	backups := t.TempDir()
	path := writeLevel(t, world, 1, 0o600)
	original, _ := os.ReadFile(path)

	f, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Doc.Compression != nbt.Gzip {
		t.Fatalf("compression = %s", f.Doc.Compression)
	}
	if _, err := nbt.SetValue(&f.Doc.Root, nbt.Path{{Name: "Data"}, {Name: "Value"}}, "2"); err != nil {
		t.Fatal(err)
	}
	backup, err := f.Save(backups)
	if err != nil {
		t.Fatal(err)
	}

	if got := valueOf(t, path); got != nbt.Int(2) {
		t.Errorf("saved value = %v", got)
	}
	if b, _ := os.ReadFile(backup); string(b) != string(original) {
		t.Error("backup doesn't hold the original bytes")
	}
	if filepath.Base(filepath.Dir(backup)) != "My World" {
		t.Errorf("backup not grouped by folder: %s", backup)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Errorf("permissions changed to %v", info.Mode().Perm())
	}
	if entries, _ := os.ReadDir(world); len(entries) != 1 {
		t.Errorf("temp files left behind: %v", entries)
	}

	// A second save works from the new contents and makes a second backup.
	nbt.SetValue(&f.Doc.Root, nbt.Path{{Name: "Data"}, {Name: "Value"}}, "3")
	backup2, err := f.Save(backups)
	if err != nil {
		t.Fatal(err)
	}
	if backup2 == backup {
		t.Error("second backup overwrote the first")
	}
}

func TestSaveRefusesWhenChangedOnDisk(t *testing.T) {
	dir := t.TempDir()
	path := writeLevel(t, dir, 1, 0o644)
	f, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	writeLevel(t, dir, 99, 0o644) // the game saves in the meantime
	if changed, _ := f.ChangedOnDisk(); !changed {
		t.Error("ChangedOnDisk = false")
	}
	nbt.SetValue(&f.Doc.Root, nbt.Path{{Name: "Data"}, {Name: "Value"}}, "2")
	if _, err := f.Save(t.TempDir()); !errors.Is(err, ErrChangedOnDisk) {
		t.Fatalf("Save error = %v, want ErrChangedOnDisk", err)
	}
	if got := valueOf(t, path); got != nbt.Int(99) {
		t.Errorf("file was overwritten: %v", got)
	}
}

func TestOpenRejectsNonNBT(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.dat")
	os.WriteFile(path, []byte("not nbt at all"), 0o644)
	if _, err := Open(path); err == nil {
		t.Fatal("expected error")
	}
}
