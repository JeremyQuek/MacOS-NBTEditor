// Package store opens NBT files and saves them safely: it refuses to save
// over a file that changed since it was opened, backs up the old version,
// and replaces the file with an atomic rename.
package store

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"nbtexplorer/internal/nbt"
)

// ErrChangedOnDisk means something else (usually Minecraft) wrote the file
// after it was opened. Saving would throw that change away.
var ErrChangedOnDisk = errors.New("the file changed on disk since it was opened")

// File is an opened NBT file.
type File struct {
	Path string
	Doc  *nbt.Document
	hash [32]byte
}

// Open reads and parses the file at path.
func Open(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := nbt.ReadFile(data)
	if err != nil {
		return nil, fmt.Errorf("%s is not a readable NBT file: %w", filepath.Base(path), err)
	}
	return &File{Path: path, Doc: doc, hash: sha256.Sum256(data)}, nil
}

// ChangedOnDisk reports whether the file no longer matches what was opened.
func (f *File) ChangedOnDisk() (bool, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return false, err
	}
	return sha256.Sum256(data) != f.hash, nil
}

// Save writes the document back to its file and returns the backup's path.
// The previous contents are copied into backupDir first.
func (f *File) Save(backupDir string) (string, error) {
	current, err := os.ReadFile(f.Path)
	if err != nil {
		return "", err
	}
	if sha256.Sum256(current) != f.hash {
		return "", ErrChangedOnDisk
	}

	data, err := nbt.WriteFile(f.Doc)
	if err != nil {
		return "", err
	}
	// Check the new bytes parse before they go anywhere near the real file.
	if _, err := nbt.ReadFile(data); err != nil {
		return "", fmt.Errorf("refusing to save, the new data doesn't read back: %w", err)
	}

	backup, err := writeBackup(backupDir, f.Path, current)
	if err != nil {
		return "", fmt.Errorf("couldn't back up the file, nothing was saved: %w", err)
	}
	if err := replace(f.Path, data, current); err != nil {
		return "", err
	}
	f.hash = sha256.Sum256(data)
	return backup, nil
}

// writeBackup stores data as backupDir/<parent folder>/<name>.<time>.bak.
func writeBackup(backupDir, path string, data []byte) (string, error) {
	dir := filepath.Join(backupDir, filepath.Base(filepath.Dir(path)))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	stamp := time.Now().Format("20060102-150405")
	base := filepath.Join(dir, filepath.Base(path)+"."+stamp)
	for i := 0; ; i++ {
		name := base + ".bak"
		if i > 0 {
			name = fmt.Sprintf("%s-%d.bak", base, i)
		}
		out, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		return name, writeAndClose(out, data)
	}
}

// replace writes data to a temp file beside path, then renames it over path
// so the file is never left half written.
func replace(path string, data, expected []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once renamed

	if err := tmp.Chmod(info.Mode().Perm()); err != nil {
		tmp.Close()
		return err
	}
	if err := writeAndClose(tmp, data); err != nil {
		return err
	}

	// Last check right before the swap, in case the game saved meanwhile.
	now, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(now, expected) {
		return ErrChangedOnDisk
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	if d, err := os.Open(filepath.Dir(path)); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

func writeAndClose(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
