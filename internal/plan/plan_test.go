package plan

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/TechieQuokka/rename/internal/group"
	"github.com/TechieQuokka/rename/internal/pattern"
	"github.com/TechieQuokka/rename/internal/source"
)

func build(t *testing.T, files []string, pat string, forced group.Type) (*Plan, error) {
	t.Helper()
	var p *pattern.Pattern
	if pat != "" {
		var err error
		if p, err = pattern.Parse(pat); err != nil {
			t.Fatal(err)
		}
	}
	return Build("photos/", &source.Listing{Files: files}, p, forced)
}

func TestBuildSeasons(t *testing.T) {
	files := []string{
		"s2_image0002.jpg", "s1_image0001.jpg", "README.md",
		"s2_image0001.jpg", "s1_image0002.jpg", "cover.jpg", ".DS_Store",
	}
	p, err := build(t, files, "season%1$02d_ep%2$03d", "")
	if err != nil {
		t.Fatal(err)
	}
	want := []source.Change{
		{From: "s1_image0001.jpg", To: "season01_ep001.jpg"},
		{From: "s1_image0002.jpg", To: "season01_ep002.jpg"},
		{From: "s2_image0001.jpg", To: "season02_ep001.jpg"},
		{From: "s2_image0002.jpg", To: "season02_ep002.jpg"},
	}
	if fmt.Sprint(p.Renames) != fmt.Sprint(want) {
		t.Errorf("renames:\n got %v\nwant %v", p.Renames, want)
	}
	if len(p.Skips) != 2 || p.Total != 5 {
		t.Errorf("skips %v total %d", p.Skips, p.Total)
	}
}

func TestDefaultPattern(t *testing.T) {
	var files []string
	for i := 1; i <= 12; i++ {
		files = append(files, fmt.Sprintf("x%d.png", i))
	}
	p, err := build(t, files, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if p.Renames[0].To != "01.png" || p.Renames[11].To != "12.png" || p.Renames[9].From != "x10.png" {
		t.Errorf("got %v", p.Renames)
	}
}

func TestCollisionDuplicate(t *testing.T) {
	_, err := build(t, []string{"a1.jpg", "b1.jpg"}, "x%1$d", "")
	if err == nil || !strings.Contains(err.Error(), "collision") {
		t.Fatalf("expected collision, got %v", err)
	}
}

func TestCollisionExisting(t *testing.T) {
	_, err := build(t, []string{"a.jpg", "b.jpg", "1.txt"}, "%d", "")
	if err != nil {
		t.Fatalf("different extension must not collide: %v", err)
	}
	_, err = Build("d/", &source.Listing{Files: []string{"a.jpg", "b.jpg"}, Occupied: []string{"2.jpg"}},
		mustParse(t, "%d"), "")
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected existing collision, got %v", err)
	}
}

func TestSwapAllowed(t *testing.T) {
	p, err := build(t, []string{"1.jpg", "2.jpg"}, "%{2,-1}d", "")
	if err != nil {
		t.Fatalf("swap must be allowed: %v", err)
	}
	if len(p.Renames) != 2 {
		t.Errorf("got %v", p.Renames)
	}
}

func TestUnchanged(t *testing.T) {
	p, err := build(t, []string{"1.jpg", "2.jpg", "x.jpg"}, "%d", "")
	if err != nil {
		t.Fatal(err)
	}
	if p.Unchanged != 2 || len(p.Renames) != 1 || p.Renames[0].To != "3.jpg" {
		t.Errorf("unchanged %d renames %v", p.Unchanged, p.Renames)
	}
}

func TestNestedOnly(t *testing.T) {
	_, err := Build("a.zip", &source.Listing{Occupied: []string{"photos"}, Nested: true}, nil, "")
	if !errors.Is(err, ErrNestedOnly) {
		t.Fatalf("got %v", err)
	}
}

func TestWritePreview(t *testing.T) {
	var files []string
	for i := 1; i <= 120; i++ {
		files = append(files, fmt.Sprintf("img%d.jpg", i))
	}
	files = append(files, "README.md")
	p, err := build(t, files, "trip_%03d", "")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	p.Write(&buf, false)
	out := buf.String()
	for _, s := range []string{
		"photos/  (image: 120, skipped: 1)",
		"img1.jpg    →  trip_001.jpg",
		"img2.jpg    →  trip_002.jpg",
		"… 117 more",
		"img120.jpg  →  trip_120.jpg",
		"skip  README.md  (minority: text)",
	} {
		if !strings.Contains(out, s) {
			t.Errorf("preview missing %q:\n%s", s, out)
		}
	}
	if got := p.Summary(false); got != "120 to rename, 1 skipped. Run with --apply to apply." {
		t.Errorf("summary %q", got)
	}

	buf.Reset()
	p.Write(&buf, true)
	if strings.Contains(buf.String(), "more") || strings.Count(buf.String(), "→") != 120 {
		t.Error("--all should list every rename")
	}
}

func TestDisplayWidth(t *testing.T) {
	if displayWidth("사진a") != 5 {
		t.Errorf("got %d", displayWidth("사진a"))
	}
}

func mustParse(t *testing.T, s string) *pattern.Pattern {
	t.Helper()
	p, err := pattern.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
