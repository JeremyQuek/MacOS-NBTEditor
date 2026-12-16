// Package config remembers the default folder and the recently opened ones.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
)

// MaxRecent is how many recent folders are kept.
const MaxRecent = 5

type Config struct {
	Default string   `json:"default"`
	Recent  []string `json:"recent"`
}

// Load reads the config at path. A missing file gives an empty config.
func Load(path string) (*Config, error) {
	c := &Config{Recent: []string{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, c); err != nil {
		return &Config{Recent: []string{}}, err
	}
	if c.Recent == nil {
		c.Recent = []string{}
	}
	return c, nil
}

// Save writes the config atomically.
func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// AddRecent moves folder to the front of the recent list.
func (c *Config) AddRecent(folder string) {
	c.Recent = slices.DeleteFunc(c.Recent, func(s string) bool { return s == folder })
	c.Recent = append([]string{folder}, c.Recent...)
	if len(c.Recent) > MaxRecent {
		c.Recent = c.Recent[:MaxRecent]
	}
}

// RemoveRecent drops folder from the recent list.
func (c *Config) RemoveRecent(folder string) {
	c.Recent = slices.DeleteFunc(c.Recent, func(s string) bool { return s == folder })
}
