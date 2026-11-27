package source

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type dirSource struct {
	path string
}

func (d *dirSource) Label() string {
	p := d.path
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	return filepath.Base(p) + "/"
}

func (d *dirSource) List() (*Listing, error) {
	entries, err := os.ReadDir(d.path)
	if err != nil {
		return nil, err
	}
	l := &Listing{}
	for _, e := range entries {
		if e.Type().IsRegular() {
			l.Files = append(l.Files, e.Name())
		} else {
			l.Occupied = append(l.Occupied, e.Name())
		}
	}
	return l, nil
}

// Apply renames in two phases (from → temp → to) so that swaps and cycles
// work. On failure it rolls back what it can.
func (d *dirSource) Apply(changes []Change) error {
	type step struct {
		from, tmp, to string
		state         int // 0 original, 1 at tmp, 2 at final
	}
	steps := make([]*step, len(changes))
	for i, c := range changes {
		tmp, err := d.tempName(i)
		if err != nil {
			return err
		}
		steps[i] = &step{
			from: filepath.Join(d.path, c.From),
			tmp:  tmp,
			to:   filepath.Join(d.path, c.To),
		}
	}

	rollback := func() {
		for _, s := range steps {
			switch s.state {
			case 2:
				_ = os.Rename(s.to, s.from)
			case 1:
				_ = os.Rename(s.tmp, s.from)
			}
		}
	}

	for _, s := range steps {
		if err := os.Rename(s.from, s.tmp); err != nil {
			rollback()
			return fmt.Errorf("rename %s: %w", filepath.Base(s.from), err)
		}
		s.state = 1
	}
	for _, s := range steps {
		if _, err := os.Lstat(s.to); err == nil {
			rollback()
			return fmt.Errorf("rename %s: %s already exists", filepath.Base(s.from), filepath.Base(s.to))
		} else if !errors.Is(err, fs.ErrNotExist) {
			rollback()
			return err
		}
		if err := os.Rename(s.tmp, s.to); err != nil {
			rollback()
			return fmt.Errorf("rename %s: %w", filepath.Base(s.from), err)
		}
		s.state = 2
	}
	return nil
}

func (d *dirSource) tempName(i int) (string, error) {
	for n := 0; n < 100; n++ {
		p := filepath.Join(d.path, fmt.Sprintf(".rename-%d-%d-%d.tmp", os.Getpid(), i, n))
		if _, err := os.Lstat(p); errors.Is(err, fs.ErrNotExist) {
			return p, nil
		}
	}
	return "", fmt.Errorf("cannot allocate temporary name")
}
