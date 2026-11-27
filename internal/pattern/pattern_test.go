package pattern

import (
	"reflect"
	"strings"
	"testing"
)

func seqVars(n int) [][]int64 { return make([][]int64, n) }

func names(t *testing.T, pat string, vars [][]int64) []string {
	t.Helper()
	p, err := Parse(pat)
	if err != nil {
		t.Fatalf("Parse(%q): %v", pat, err)
	}
	res, err := p.Render(vars)
	if err != nil {
		t.Fatalf("Render(%q): %v", pat, err)
	}
	out := make([]string, len(res))
	for i, r := range res {
		if r.Skip != "" {
			out[i] = "SKIP:" + r.Skip
		} else {
			out[i] = r.Name
		}
	}
	return out
}

func TestRenderSequence(t *testing.T) {
	tests := []struct {
		pat  string
		n    int
		want []string
	}{
		{"img_%d", 3, []string{"img_1", "img_2", "img_3"}},
		{"img_%03d", 2, []string{"img_001", "img_002"}},
		{"img_%3d", 2, []string{"img_  1", "img_  2"}},
		{"img_%-3d|", 2, []string{"img_1  |", "img_2  |"}},
		{"img_%+d", 2, []string{"img_+1", "img_+2"}},
		{"img_%{10}03d", 2, []string{"img_010", "img_011"}},
		{"img_%{10,5}03d", 3, []string{"img_010", "img_015", "img_020"}},
		{"img_%{-1}d", 3, []string{"img_-1", "img_0", "img_1"}},
		{"img_%{1,0.5}.1f", 3, []string{"img_1.0", "img_1.5", "img_2.0"}},
		{"100%%_%d", 1, []string{"100%_1"}},
		{"%c", 3, []string{"a", "b", "c"}},
		{"%c", 26, nil}, // checked below
		{"%2c", 2, []string{"aa", "ab"}},
	}
	for _, tt := range tests {
		if tt.want == nil {
			continue
		}
		got := names(t, tt.pat, seqVars(tt.n))
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%q: got %q, want %q", tt.pat, got, tt.want)
		}
	}
}

func TestLetterAutoWidth(t *testing.T) {
	got := names(t, "%c", seqVars(26))
	if got[0] != "a" || got[25] != "z" {
		t.Errorf("26: got %q..%q", got[0], got[25])
	}
	got = names(t, "%c", seqVars(30))
	if got[0] != "aa" || got[25] != "az" || got[26] != "ba" || got[29] != "bd" {
		t.Errorf("30: got %q %q %q %q", got[0], got[25], got[26], got[29])
	}
	got = names(t, "%{1,5}c", seqVars(10)) // max 46 → 2 letters
	if got[0] != "aa" || got[9] != "bt" {
		t.Errorf("{1,5}: got %q %q", got[0], got[9])
	}
}

func TestLetterWidthTooSmall(t *testing.T) {
	p, _ := Parse("%1c")
	if _, err := p.Render(seqVars(27)); err == nil {
		t.Fatal("expected error for width too small")
	}
}

func TestLetterNonPositiveSkipped(t *testing.T) {
	got := names(t, "%{0}c", seqVars(2))
	want := []string{"SKIP:non-positive value for %c", "a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderVars(t *testing.T) {
	vars := [][]int64{{1, 1}, {1, 2}, {2, 1}, {2}}
	got := names(t, "s%1$02d_ep%2$03d_%d", vars)
	want := []string{"s01_ep001_1", "s01_ep002_2", "s02_ep001_3", "SKIP:missing $2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}

	got = names(t, "%1$c", [][]int64{{1}, {2}, {30}})
	want = []string{"aa", "ab", "bd"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%%1$c: got %q, want %q", got, want)
	}
}

func TestVerbTerminates(t *testing.T) {
	got := names(t, "%1$03d1", [][]int64{{7}})
	if got[0] != "0071" {
		t.Errorf("got %q", got[0])
	}
}

func TestParseErrors(t *testing.T) {
	bad := []string{
		"", "a/b", "%", "%03", "%x", "%{1", "%{a}d", "%{1,2,3}d",
		"%{1.5}d", "%{1,0.5}c", "%.2d", "%0$d", "%{1}2$d", "%.f",
	}
	for _, s := range bad {
		if _, err := Parse(s); err == nil {
			t.Errorf("Parse(%q): expected error", s)
		}
	}
}

func TestDefault(t *testing.T) {
	if got := Default(120).String(); got != "%03d" {
		t.Errorf("Default(120) = %q", got)
	}
	if got := Default(9).String(); got != "%01d" {
		t.Errorf("Default(9) = %q", got)
	}
}

func TestMaxVar(t *testing.T) {
	p, _ := Parse("%3$d_%1$d_%d")
	if p.MaxVar() != 3 {
		t.Errorf("MaxVar = %d", p.MaxVar())
	}
	if !strings.Contains(p.String(), "%3$d") {
		t.Error("String lost source")
	}
}
