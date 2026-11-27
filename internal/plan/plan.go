// Package plan builds and validates the old → new mapping and prints the preview.
package plan

import (
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"

	"golang.org/x/text/width"

	"github.com/TechieQuokka/rename/internal/extract"
	"github.com/TechieQuokka/rename/internal/group"
	"github.com/TechieQuokka/rename/internal/pattern"
	"github.com/TechieQuokka/rename/internal/sorter"
	"github.com/TechieQuokka/rename/internal/source"
)

// ErrNestedOnly is returned when there are no top-level files but nested ones exist.
var ErrNestedOnly = errors.New("no files at top level (nested folders are not supported; extract first)")

// Skip is a file left untouched, with the reason.
type Skip struct {
	Name, Reason string
}

// Plan is the validated set of renames.
type Plan struct {
	Label     string
	Type      group.Type
	Total     int // files of the target type
	Renames   []source.Change
	Skips     []Skip
	Unchanged int
}

// Build computes the plan. pat may be nil for the default pattern;
// forced may be empty for automatic type selection.
func Build(label string, l *source.Listing, pat *pattern.Pattern, forced group.Type) (*Plan, error) {
	p := &Plan{Label: label}

	occupied := map[string]bool{}
	for _, n := range l.Occupied {
		occupied[n] = true
	}

	var visible []string
	for _, n := range l.Files {
		if group.Ignored(n) {
			occupied[n] = true
			continue
		}
		visible = append(visible, n)
	}
	if len(visible) == 0 {
		if l.Nested {
			return nil, ErrNestedOnly
		}
		return nil, errors.New("no files to rename")
	}

	typ, err := group.Select(visible, forced)
	if err != nil {
		return nil, err
	}
	p.Type = typ

	var targets []string
	for _, n := range visible {
		t := group.Of(n)
		switch {
		case t == typ:
			targets = append(targets, n)
		case forced != "":
			p.Skips = append(p.Skips, Skip{n, "type: " + string(t)})
		default:
			p.Skips = append(p.Skips, Skip{n, "minority: " + string(t)})
		}
	}
	p.Total = len(targets)
	if len(targets) == 0 {
		return nil, fmt.Errorf("no %s files", typ)
	}
	sorter.Sort(targets)

	// Extract numbers; files with unusable numbers are skipped before rendering.
	var eligible []string
	var vars [][]int64
	for _, n := range targets {
		base, _ := splitExt(n)
		vs, err := extract.Numbers(base)
		if err != nil {
			p.Skips = append(p.Skips, Skip{n, err.Error()})
			continue
		}
		eligible = append(eligible, n)
		vars = append(vars, vs)
	}

	if pat == nil {
		pat = pattern.Default(len(eligible))
	}
	results, err := pat.Render(vars)
	if err != nil {
		return nil, err
	}

	var renames []source.Change
	for k, res := range results {
		old := eligible[k]
		if res.Skip != "" {
			p.Skips = append(p.Skips, Skip{old, res.Skip})
			continue
		}
		_, ext := splitExt(old)
		name := res.Name + ext
		if err := validName(name); err != nil {
			return nil, fmt.Errorf("%s → %q: %w", old, name, err)
		}
		if name == old {
			p.Unchanged++
			continue
		}
		renames = append(renames, source.Change{From: old, To: name})
	}

	// Everything not being renamed away keeps its name.
	movingAway := map[string]bool{}
	for _, c := range renames {
		movingAway[c.From] = true
	}
	for _, n := range visible {
		if !movingAway[n] {
			occupied[n] = true
		}
	}
	if err := checkCollisions(renames, occupied); err != nil {
		return nil, err
	}

	p.Renames = renames
	sortSkips(p.Skips)
	return p, nil
}

func checkCollisions(renames []source.Change, occupied map[string]bool) error {
	byNew := map[string][]string{}
	var order []string
	for _, c := range renames {
		if _, ok := byNew[c.To]; !ok {
			order = append(order, c.To)
		}
		byNew[c.To] = append(byNew[c.To], c.From)
	}
	var msgs []string
	for _, to := range order {
		froms := byNew[to]
		switch {
		case len(froms) > 3:
			msgs = append(msgs, fmt.Sprintf("%s, … (%d files) → %s", strings.Join(froms[:3], ", "), len(froms), to))
		case len(froms) > 1:
			msgs = append(msgs, fmt.Sprintf("%s → %s", strings.Join(froms, ", "), to))
		case occupied[to]:
			msgs = append(msgs, fmt.Sprintf("%s → %s (already exists)", froms[0], to))
		}
	}
	if len(msgs) == 0 {
		return nil
	}
	const limit = 5
	extra := ""
	if len(msgs) > limit {
		extra = fmt.Sprintf("\n  … %d more", len(msgs)-limit)
		msgs = msgs[:limit]
	}
	return fmt.Errorf("name collision, nothing applied:\n  %s%s", strings.Join(msgs, "\n  "), extra)
}

func validName(name string) error {
	switch {
	case name == "." || name == "..":
		return errors.New("invalid name")
	case len(name) > 255:
		return errors.New("name too long (max 255 bytes)")
	}
	return nil
}

// splitExt splits "a.b.jpg" into "a.b" and ".jpg".
func splitExt(name string) (base, ext string) {
	ext = path.Ext(name)
	return strings.TrimSuffix(name, ext), ext
}

func sortSkips(skips []Skip) {
	names := make([]string, len(skips))
	for i, s := range skips {
		names[i] = s.Name
	}
	sorter.Sort(names)
	rank := make(map[string]int, len(names))
	for i, n := range names {
		rank[n] = i
	}
	sort.SliceStable(skips, func(i, j int) bool { return rank[skips[i].Name] < rank[skips[j].Name] })
}

// Write prints the preview list. With all=false, only the first 2 and the
// last 1 renames are shown (all if ≤ 3). Skips are always listed in full.
func (p *Plan) Write(w io.Writer, all bool) {
	fmt.Fprintf(w, "%s  (%s: %d, skipped: %d)\n", p.Label, p.Type, p.Total, len(p.Skips))

	if len(p.Renames) > 0 {
		fmt.Fprintln(w)
		shown := p.Renames
		hidden := 0
		if !all && len(p.Renames) > 3 {
			shown = []source.Change{p.Renames[0], p.Renames[1], p.Renames[len(p.Renames)-1]}
			hidden = len(p.Renames) - 3
		}
		col := 0
		for _, c := range shown {
			col = max(col, displayWidth(c.From))
		}
		for i, c := range shown {
			if hidden > 0 && i == 2 {
				fmt.Fprintf(w, "  … %d more\n", hidden)
			}
			fmt.Fprintf(w, "  %s  →  %s\n", pad(c.From, col), c.To)
		}
	}

	if len(p.Skips) > 0 {
		fmt.Fprintln(w)
		col := 0
		for _, s := range p.Skips {
			col = max(col, displayWidth(s.Name))
		}
		for _, s := range p.Skips {
			fmt.Fprintf(w, "  skip  %s  (%s)\n", pad(s.Name, col), s.Reason)
		}
	}
	fmt.Fprintln(w)
}

// Summary returns the final line.
func (p *Plan) Summary(applied bool) string {
	if len(p.Renames) == 0 {
		return "nothing to rename." + p.tail()
	}
	if applied {
		return fmt.Sprintf("%d renamed, %d skipped.%s", len(p.Renames), len(p.Skips), p.tail())
	}
	return fmt.Sprintf("%d to rename, %d skipped.%s Run with --apply to apply.", len(p.Renames), len(p.Skips), p.tail())
}

func (p *Plan) tail() string {
	if p.Unchanged == 0 {
		return ""
	}
	return fmt.Sprintf(" (%d unchanged)", p.Unchanged)
}

// displayWidth counts East Asian wide/fullwidth runes as 2 columns.
func displayWidth(s string) int {
	n := 0
	for _, r := range s {
		switch width.LookupRune(r).Kind() {
		case width.EastAsianWide, width.EastAsianFullwidth:
			n += 2
		default:
			n++
		}
	}
	return n
}

func pad(s string, col int) string {
	return s + strings.Repeat(" ", max(col-displayWidth(s), 0))
}
