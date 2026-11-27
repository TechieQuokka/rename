// Package source lists and renames top-level files in a directory or zip.
package source

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Listing is the top-level content of a source.
type Listing struct {
	Files    []string // top-level regular files
	Occupied []string // other top-level names (directories, links, …)
	Nested   bool     // entries exist below the top level
}

// Change renames one top-level file.
type Change struct {
	From, To string
}

// Source is a container of files that can be renamed.
type Source interface {
	// Label is a short display name ("photos/", "photos.zip").
	Label() string
	// List returns the top-level content.
	List() (*Listing, error)
	// Apply performs all changes, or none on failure.
	Apply(changes []Change) error
}

// Open returns the Source for path: a directory or a .zip file.
func Open(path string) (Source, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	switch {
	case st.IsDir():
		return &dirSource{path: path}, nil
	case st.Mode().IsRegular() && strings.EqualFold(filepath.Ext(path), ".zip"):
		return &zipSource{path: path}, nil
	default:
		return nil, fmt.Errorf("%s: not a directory or zip file", path)
	}
}
