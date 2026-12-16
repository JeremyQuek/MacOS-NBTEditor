// Package saves finds Minecraft Java worlds inside launcher and instance
// folders (vanilla, Prism, CurseForge, Modrinth).
package saves

import (
	"encoding/base64"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"nbtexplorer/internal/nbt"
)

// World is one save folder.
type World struct {
	Name       string    `json:"name"`
	Folder     string    `json:"folder"`
	Path       string    `json:"path"`
	Icon       string    `json:"icon"`       // data: URL, or empty
	LastPlayed int64     `json:"lastPlayed"` // Unix milliseconds
	Version    string    `json:"version"`
	Mode       string    `json:"mode"`
	InUse      bool      `json:"inUse"`
	Files      []DatFile `json:"files"`
}

// DatFile is an editable file inside a world.
type DatFile struct {
	Path string `json:"path"`
	Rel  string `json:"rel"`
	Size int64  `json:"size"`
}

// Group is the worlds of one saves folder.
type Group struct {
	Instance string  `json:"instance"`
	SavesDir string  `json:"savesDir"`
	Worlds   []World `json:"worlds"`
}

// Launcher is a known launcher folder found on this Mac.
type Launcher struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Detect lists the launcher folders that exist under home.
func Detect(home string) []Launcher {
	support := filepath.Join(home, "Library", "Application Support")
	known := []Launcher{
		{"Minecraft Launcher", filepath.Join(support, "minecraft")},
		{"Prism Launcher", filepath.Join(support, "PrismLauncher", "instances")},
		{"Modrinth App", filepath.Join(support, "ModrinthApp", "profiles")},
		{"Modrinth App", filepath.Join(support, "com.modrinth.theseus", "profiles")},
		{"CurseForge", filepath.Join(home, "Documents", "curseforge", "minecraft", "Instances")},
	}
	var found []Launcher
	for _, l := range known {
		if isDir(l.Path) {
			found = append(found, l)
		}
	}
	return found
}

// Scan finds worlds in folder. folder may be a world, a saves folder, an
// instance folder, or a launcher folder holding several instances.
func Scan(folder string) ([]Group, error) {
	if _, err := os.Stat(folder); err != nil {
		return nil, err
	}
	if isWorld(folder) {
		saves := filepath.Dir(folder)
		return []Group{{Instance: instanceName(saves), SavesDir: saves, Worlds: []World{readWorld(folder)}}}, nil
	}
	if dir := savesDirIn(folder); dir != "" {
		return []Group{scanSaves(dir)}, nil
	}

	// A launcher folder: look one level down for instances.
	var groups []Group
	for _, parent := range []string{folder, filepath.Join(folder, "instances"), filepath.Join(folder, "profiles"), filepath.Join(folder, "Instances")} {
		entries, err := os.ReadDir(parent)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			if dir := savesDirIn(filepath.Join(parent, e.Name())); dir != "" {
				if g := scanSaves(dir); len(g.Worlds) > 0 {
					groups = append(groups, g)
				}
			}
		}
		if len(groups) > 0 {
			break
		}
	}
	sort.SliceStable(groups, func(i, j int) bool {
		return strings.ToLower(groups[i].Instance) < strings.ToLower(groups[j].Instance)
	})
	return groups, nil
}

// savesDirIn returns the saves folder for dir, or "" if there isn't one.
func savesDirIn(dir string) string {
	if filepath.Base(dir) == "saves" && isDir(dir) {
		return dir
	}
	for _, sub := range []string{"saves", ".minecraft/saves", "minecraft/saves"} {
		if p := filepath.Join(dir, sub); isDir(p) {
			return p
		}
	}
	if hasWorlds(dir) {
		return dir
	}
	return ""
}

// instanceName names a saves folder after the instance that holds it.
func instanceName(savesDir string) string {
	parent := filepath.Dir(savesDir)
	if b := filepath.Base(parent); b == ".minecraft" || b == "minecraft" && filepath.Base(filepath.Dir(parent)) != "Application Support" {
		parent = filepath.Dir(parent)
	}
	if filepath.Base(parent) == "minecraft" {
		return "Minecraft"
	}
	return filepath.Base(parent)
}

func scanSaves(dir string) Group {
	g := Group{Instance: instanceName(dir), SavesDir: dir, Worlds: []World{}}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		if e.IsDir() && isWorld(p) {
			g.Worlds = append(g.Worlds, readWorld(p))
		}
	}
	sort.SliceStable(g.Worlds, func(i, j int) bool { return g.Worlds[i].LastPlayed > g.Worlds[j].LastPlayed })
	return g
}

func readWorld(dir string) World {
	w := World{Name: filepath.Base(dir), Folder: filepath.Base(dir), Path: dir, InUse: InUse(dir)}

	if data, err := os.ReadFile(filepath.Join(dir, "level.dat")); err == nil {
		if doc, err := nbt.ReadFile(data); err == nil {
			if root, ok := doc.Root.(*nbt.Compound); ok {
				if d, ok := root.Get("Data").(*nbt.Compound); ok {
					readLevelData(&w, d)
				}
			}
		}
	}
	if png, err := os.ReadFile(filepath.Join(dir, "icon.png")); err == nil && len(png) < 1<<20 {
		w.Icon = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	}
	w.Files = datFiles(dir)
	return w
}

func readLevelData(w *World, d *nbt.Compound) {
	if s, ok := d.Get("LevelName").(nbt.String); ok && s != "" {
		w.Name = string(s)
	}
	if t, ok := d.Get("LastPlayed").(nbt.Long); ok {
		w.LastPlayed = int64(t)
	}
	if v, ok := d.Get("Version").(*nbt.Compound); ok {
		if s, ok := v.Get("Name").(nbt.String); ok {
			w.Version = string(s)
		}
	}
	// Newer versions moved the flag into difficulty_settings.
	hardcore, _ := d.Get("hardcore").(nbt.Byte)
	if ds, ok := d.Get("difficulty_settings").(*nbt.Compound); ok {
		if h, ok := ds.Get("hardcore").(nbt.Byte); ok {
			hardcore = h
		}
	}
	if hardcore != 0 {
		w.Mode = "Hardcore"
	} else if m, ok := d.Get("GameType").(nbt.Int); ok {
		modes := []string{"Survival", "Creative", "Adventure", "Spectator"}
		if int(m) >= 0 && int(m) < len(modes) {
			w.Mode = modes[m]
		}
	}
}

// Folders that hold chunk data (.mca) and can be huge; nothing to edit there.
var skipDirs = map[string]bool{"region": true, "entities": true, "poi": true, "datapacks": true}

// datFiles lists .dat files up to five folders deep (mod dimensions nest
// deeply), level.dat first.
func datFiles(world string) []DatFile {
	files := []DatFile{}
	filepath.WalkDir(world, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(world, p)
		if d.IsDir() {
			if p != world && (skipDirs[d.Name()] || strings.Count(rel, string(filepath.Separator)) >= 5) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".dat") && !strings.HasPrefix(d.Name(), ".") {
			var size int64
			if info, err := d.Info(); err == nil {
				size = info.Size()
			}
			files = append(files, DatFile{Path: p, Rel: filepath.ToSlash(rel), Size: size})
		}
		return nil
	})
	sort.SliceStable(files, func(i, j int) bool {
		a, b := files[i].Rel, files[j].Rel
		if (a == "level.dat") != (b == "level.dat") {
			return a == "level.dat"
		}
		if strings.Contains(a, "/") != strings.Contains(b, "/") {
			return !strings.Contains(a, "/")
		}
		return a < b
	})
	return files
}

// InUse reports whether Minecraft has the world open. The game holds an
// fcntl lock on session.lock for as long as the world is loaded.
func InUse(world string) bool {
	f, err := os.Open(filepath.Join(world, "session.lock"))
	if err != nil {
		return false
	}
	defer f.Close()
	lk := syscall.Flock_t{Type: syscall.F_WRLCK, Whence: 0, Start: 0, Len: 0}
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_GETLK, &lk); err != nil {
		return false
	}
	return lk.Type != syscall.F_UNLCK
}

// WorldOf returns the world folder holding file, or "" if it isn't in one.
func WorldOf(file string) string {
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if isWorld(dir) {
			return dir
		}
		if parent := filepath.Dir(dir); parent == dir {
			return ""
		}
	}
}

func isWorld(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "level.dat"))
	return err == nil && !info.IsDir()
}

func hasWorlds(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() && isWorld(filepath.Join(dir, e.Name())) {
			return true
		}
	}
	return false
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}
