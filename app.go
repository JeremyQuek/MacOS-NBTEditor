package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"nbtexplorer/internal/config"
	"nbtexplorer/internal/nbt"
	"nbtexplorer/internal/saves"
	"nbtexplorer/internal/store"
)

// Error prefixes the interface checks for to offer a follow-up action.
const (
	errChangedOnDisk = "changed-on-disk: "
	errWorldInUse    = "world-in-use: "
)

// App holds the open file and settings. Its exported methods are called
// from the interface.
type App struct {
	ctx     context.Context
	mu      sync.Mutex
	dataDir string
	cfg     *config.Config
	file    *store.File
	dirty   bool
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	a.dataDir = filepath.Join(base, appName)
	a.cfg, err = config.Load(a.configPath())
	if err != nil {
		runtime.LogWarningf(ctx, "config unreadable, starting fresh: %v", err)
	}
}

func (a *App) configPath() string { return filepath.Join(a.dataDir, "config.json") }
func (a *App) backupDir() string  { return filepath.Join(a.dataDir, "backups") }

// beforeClose asks before quitting with unsaved changes.
func (a *App) beforeClose(ctx context.Context) bool {
	a.mu.Lock()
	dirty, name := a.dirty, ""
	if a.file != nil {
		name = filepath.Base(a.file.Path)
	}
	a.mu.Unlock()
	if !dirty {
		return false
	}
	choice, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type:          runtime.QuestionDialog,
		Title:         "Quit without saving?",
		Message:       fmt.Sprintf("Your changes to %s haven't been saved.", name),
		Buttons:       []string{"Quit", "Cancel"},
		DefaultButton: "Cancel",
		CancelButton:  "Cancel",
	})
	return err != nil || choice != "Quit"
}

// --- Folders -------------------------------------------------------------

type RecentFolder struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
}

type Home struct {
	Default         string           `json:"default"`
	DefaultExists   bool             `json:"defaultExists"`
	Recent          []RecentFolder   `json:"recent"`
	Detected        []saves.Launcher `json:"detected"`
	BackupDirectory string           `json:"backupDirectory"`
	HomeDir         string           `json:"homeDir"`
}

// Home returns what the file selector shows.
func (a *App) Home() Home {
	a.mu.Lock()
	defer a.mu.Unlock()
	h := Home{Default: a.cfg.Default, Recent: []RecentFolder{}, BackupDirectory: a.backupDir()}
	h.DefaultExists = h.Default != "" && isDir(h.Default)
	for _, p := range a.cfg.Recent {
		h.Recent = append(h.Recent, RecentFolder{Path: p, Exists: isDir(p)})
	}
	if home, err := os.UserHomeDir(); err == nil {
		h.HomeDir = home
		h.Detected = saves.Detect(home)
	}
	if h.Detected == nil {
		h.Detected = []saves.Launcher{}
	}
	return h
}

type Browse struct {
	Folder string        `json:"folder"`
	Groups []saves.Group `json:"groups"`
}

// OpenFolder scans folder for worlds. remember adds it to the recent list.
func (a *App) OpenFolder(folder string, remember bool) (*Browse, error) {
	groups, err := saves.Scan(folder)
	if err != nil {
		return nil, fmt.Errorf("couldn't open %s: %w", folder, err)
	}
	// A saves folder can exist with nothing in it (a fresh launcher install).
	groups = slices.DeleteFunc(groups, func(g saves.Group) bool { return len(g.Worlds) == 0 })
	if len(groups) == 0 {
		return nil, fmt.Errorf("no Minecraft worlds found in %s", folder)
	}
	if remember {
		a.mu.Lock()
		a.cfg.AddRecent(folder)
		err := a.cfg.Save(a.configPath())
		a.mu.Unlock()
		if err != nil {
			runtime.LogWarningf(a.ctx, "saving config: %v", err)
		}
	}
	return &Browse{Folder: folder, Groups: groups}, nil
}

// SetDefault stars folder as the one opened on launch; "" clears it.
func (a *App) SetDefault(folder string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.Default = folder
	return a.cfg.Save(a.configPath())
}

func (a *App) RemoveRecent(folder string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.RemoveRecent(folder)
	return a.cfg.Save(a.configPath())
}

// ChooseFolder shows the macOS folder picker. It returns "" if cancelled.
func (a *App) ChooseFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "Choose a Minecraft folder",
		CanCreateDirectories: false,
	})
}

// ChooseFile shows the macOS file picker. It returns "" if cancelled.
func (a *App) ChooseFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Open an NBT file",
		Filters: []runtime.FileFilter{
			{DisplayName: "NBT files (*.dat, *.nbt)", Pattern: "*.dat;*.dat_old;*.nbt"},
		},
	})
}

type Resolved struct {
	Path string `json:"path"`
	Kind string `json:"kind"` // "dir", "file" or "missing"
}

// ResolvePath cleans up a pasted or dropped path and says what it points to.
func (a *App) ResolvePath(input string) Resolved {
	p := cleanPath(input)
	info, err := os.Stat(p)
	switch {
	case err != nil:
		return Resolved{p, "missing"}
	case info.IsDir():
		return Resolved{p, "dir"}
	}
	return Resolved{p, "file"}
}

// cleanPath accepts the forms people paste: surrounding quotes, ~/,
// file:// URLs and Terminal-style backslash escapes ("My\ World").
func cleanPath(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		s = s[1 : len(s)-1]
	}
	if strings.HasPrefix(s, "file://") {
		if u, err := url.Parse(s); err == nil {
			s = u.Path
		}
	} else if strings.Contains(s, `\`) {
		var b strings.Builder
		for i := 0; i < len(s); i++ {
			if s[i] == '\\' && i+1 < len(s) {
				i++
			}
			b.WriteByte(s[i])
		}
		s = b.String()
	}
	if s == "~" || strings.HasPrefix(s, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			s = home + s[1:]
		}
	}
	if s == "" {
		return ""
	}
	if abs, err := filepath.Abs(s); err == nil {
		s = abs
	}
	return s
}

// Reveal shows path in Finder.
func (a *App) Reveal(path string) error {
	return exec.Command("open", "-R", path).Run()
}

// OpenInFinder opens the folder at path in a Finder window.
func (a *App) OpenInFinder(path string) error {
	return exec.Command("open", path).Run()
}

// RevealBackups opens the backups folder in Finder.
func (a *App) RevealBackups() error {
	if err := os.MkdirAll(a.backupDir(), 0o755); err != nil {
		return err
	}
	return exec.Command("open", a.backupDir()).Run()
}

// --- Editor --------------------------------------------------------------

type DocView struct {
	Path        string   `json:"path"`
	Name        string   `json:"name"`
	World       string   `json:"world"`
	WorldPath   string   `json:"worldPath"`
	InUse       bool     `json:"inUse"`
	Compression string   `json:"compression"`
	Root        nbt.Node `json:"root"`
	Dirty       bool     `json:"dirty"`
}

// OpenFile opens path for editing, discarding any open file.
func (a *App) OpenFile(path string) (*DocView, error) {
	f, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.file, a.dirty = f, false
	return a.view(), nil
}

// Reload re-reads the open file from disk, discarding edits.
func (a *App) Reload() (*DocView, error) {
	a.mu.Lock()
	f := a.file
	a.mu.Unlock()
	if f == nil {
		return nil, errors.New("no file is open")
	}
	return a.OpenFile(f.Path)
}

// CloseFile forgets the open file and any unsaved edits.
func (a *App) CloseFile() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.file, a.dirty = nil, false
}

// view builds a DocView; a.mu must be held.
func (a *App) view() *DocView {
	f := a.file
	v := &DocView{
		Path:        f.Path,
		Name:        filepath.Base(f.Path),
		Compression: f.Doc.Compression.String(),
		Root:        nbt.View(f.Doc.Name, f.Doc.Root),
		Dirty:       a.dirty,
	}
	if w := saves.WorldOf(f.Path); w != "" {
		v.World, v.WorldPath, v.InUse = filepath.Base(w), w, saves.InUse(w)
	}
	return v
}

type EditResult struct {
	Root  nbt.Node `json:"root"`
	Dirty bool     `json:"dirty"`
	Focus []any    `json:"focus"`
}

// edit runs fn on the open document and returns the new tree.
func (a *App) edit(rawPath []any, fn func(root *nbt.Tag, p nbt.Path) (nbt.Path, bool, error)) (*EditResult, error) {
	p, err := nbt.PathFromJSON(rawPath)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.file == nil {
		return nil, errors.New("no file is open")
	}
	focus, changed, err := fn(&a.file.Doc.Root, p)
	if err != nil {
		return nil, err
	}
	a.dirty = a.dirty || changed
	return &EditResult{
		Root:  nbt.View(a.file.Doc.Name, a.file.Doc.Root),
		Dirty: a.dirty,
		Focus: pathToJSON(focus),
	}, nil
}

// SetValue changes the value at path, parsing text for the tag's type.
func (a *App) SetValue(path []any, text string) (*EditResult, error) {
	return a.edit(path, func(root *nbt.Tag, p nbt.Path) (nbt.Path, bool, error) {
		changed, err := nbt.SetValue(root, p, text)
		return p, changed, err
	})
}

// Rename renames the compound entry at path.
func (a *App) Rename(path []any, name string) (*EditResult, error) {
	return a.edit(path, func(root *nbt.Tag, p nbt.Path) (nbt.Path, bool, error) {
		if err := nbt.Rename(root, p, name); err != nil {
			return nil, false, err
		}
		renamed := append(nbt.Path{}, p...)
		renamed[len(p)-1].Name = name
		return renamed, p[len(p)-1].Name != name, nil
	})
}

// Delete removes the tag or array element at path.
func (a *App) Delete(path []any) (*EditResult, error) {
	return a.edit(path, func(root *nbt.Tag, p nbt.Path) (nbt.Path, bool, error) {
		err := nbt.Delete(root, p)
		return p[:max(len(p)-1, 0)], err == nil, err
	})
}

// Add appends a new tag of type tagType to the container at path.
func (a *App) Add(path []any, name string, tagType int) (*EditResult, error) {
	return a.edit(path, func(root *nbt.Tag, p nbt.Path) (nbt.Path, bool, error) {
		np, err := nbt.Add(root, p, name, nbt.Type(tagType))
		return np, err == nil, err
	})
}

type SaveResult struct {
	Backup string `json:"backup"`
}

// Save writes the open file. Unless force is set it refuses while the
// world is open in Minecraft, since the game would overwrite the edit.
func (a *App) Save(force bool) (*SaveResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.file == nil {
		return nil, errors.New("no file is open")
	}
	if w := saves.WorldOf(a.file.Path); !force && w != "" && saves.InUse(w) {
		return nil, errors.New(errWorldInUse + "Minecraft has this world open")
	}
	backup, err := a.file.Save(a.backupDir())
	if errors.Is(err, store.ErrChangedOnDisk) {
		return nil, errors.New(errChangedOnDisk + err.Error())
	}
	if err != nil {
		return nil, err
	}
	a.dirty = false
	return &SaveResult{Backup: backup}, nil
}

// --- helpers -------------------------------------------------------------

func pathToJSON(p nbt.Path) []any {
	out := make([]any, len(p))
	for i, s := range p {
		if s.IsIndex {
			out[i] = s.Index
		} else {
			out[i] = s.Name
		}
	}
	return out
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}
