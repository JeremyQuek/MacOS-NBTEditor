package main

import (
	"os"
	"testing"
)

func TestCleanPath(t *testing.T) {
	home, _ := os.UserHomeDir()
	cases := map[string]string{
		"  /a/b  ":                    "/a/b",
		`"/My Saves/World"`:           "/My Saves/World",
		`'/My Saves/World'`:           "/My Saves/World",
		`/My\ Saves/World\ \(1\)`:     "/My Saves/World (1)",
		"~/Library":                   home + "/Library",
		"file:///Users/x/My%20World/": "/Users/x/My World",
		"/a/b/":                       "/a/b",
		"":                            "",
	}
	for in, want := range cases {
		if got := cleanPath(in); got != want {
			t.Errorf("cleanPath(%q) = %q, want %q", in, got, want)
		}
	}
}
