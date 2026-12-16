package config

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestRecentAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.json")
	c, err := Load(path)
	if err != nil || c.Default != "" || len(c.Recent) != 0 {
		t.Fatalf("missing file should load empty: %+v %v", c, err)
	}

	for _, f := range []string{"a", "b", "c", "d", "e", "f", "c"} {
		c.AddRecent(f)
	}
	want := []string{"c", "f", "e", "d", "b"}
	if !slices.Equal(c.Recent, want) {
		t.Fatalf("recent = %v, want %v", c.Recent, want)
	}
	c.RemoveRecent("f")
	c.Default = "e"
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Default != "e" || !slices.Equal(got.Recent, []string{"c", "e", "d", "b"}) {
		t.Fatalf("reloaded %+v", got)
	}
}
