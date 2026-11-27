// Package pattern parses and renders printf-style rename patterns.
//
// Grammar:
//
//	%[{start[,interval]}][flag][width][.prec]verb   sequence
//	%N$[flag][width][.prec]verb                     Nth number in filename
//	%%                                              literal %
package pattern

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Kind is the source of a directive's value.
type Kind int

const (
	// Seq takes its value from the file's position in the sorted list.
	Seq Kind = iota
	// Var takes its value from a number extracted from the filename.
	Var
)

// Directive is a single %-directive in a pattern.
type Directive struct {
	Kind     Kind
	Index    int     // 1-based variable index (Var only)
	Start    float64 // Seq only
	Interval float64 // Seq only
	Zero     bool
	Minus    bool
	Plus     bool
	Width    int // -1 if not given
	Prec     int // -1 if not given (f only)
	Verb     byte
}

// token is either a literal or a directive.
type token struct {
	lit string
	dir *Directive
}

// Pattern is a parsed rename pattern.
type Pattern struct {
	src    string
	tokens []token
}

// String returns the original pattern source.
func (p *Pattern) String() string { return p.src }

// Directives returns the directives in order of appearance.
func (p *Pattern) Directives() []*Directive {
	var ds []*Directive
	for _, t := range p.tokens {
		if t.dir != nil {
			ds = append(ds, t.dir)
		}
	}
	return ds
}

// MaxVar returns the highest variable index referenced, or 0.
func (p *Pattern) MaxVar() int {
	m := 0
	for _, d := range p.Directives() {
		if d.Kind == Var && d.Index > m {
			m = d.Index
		}
	}
	return m
}

// Default returns the pattern used when none is given: zero-padded
// sequence wide enough for count.
func Default(count int) *Pattern {
	w := len(strconv.Itoa(max(count, 1)))
	p, err := Parse(fmt.Sprintf("%%0%dd", w))
	if err != nil {
		panic(err) // unreachable
	}
	return p
}

// Parse parses a pattern string.
func Parse(s string) (*Pattern, error) {
	if s == "" {
		return nil, fmt.Errorf("empty pattern")
	}
	if i := strings.IndexAny(s, "/\x00"); i >= 0 {
		return nil, fmt.Errorf("pattern contains invalid character %q", s[i])
	}

	p := &Pattern{src: s}
	var lit strings.Builder
	flushLit := func() {
		if lit.Len() > 0 {
			p.tokens = append(p.tokens, token{lit: lit.String()})
			lit.Reset()
		}
	}

	for i := 0; i < len(s); {
		c := s[i]
		if c != '%' {
			lit.WriteByte(c)
			i++
			continue
		}
		if i+1 < len(s) && s[i+1] == '%' {
			lit.WriteByte('%')
			i += 2
			continue
		}
		d, n, err := parseDirective(s[i:])
		if err != nil {
			return nil, fmt.Errorf("at position %d: %w", i+1, err)
		}
		flushLit()
		p.tokens = append(p.tokens, token{dir: d})
		i += n
	}
	flushLit()
	return p, nil
}

// parseDirective parses one directive starting at s[0] == '%'.
// It returns the directive and the number of bytes consumed.
func parseDirective(s string) (*Directive, int, error) {
	d := &Directive{Kind: Seq, Start: 1, Interval: 1, Width: -1, Prec: -1}
	i := 1

	// {start[,interval]}
	hasBrace := false
	if i < len(s) && s[i] == '{' {
		end := strings.IndexByte(s[i:], '}')
		if end < 0 {
			return nil, 0, fmt.Errorf("unclosed '{'")
		}
		if err := parseBrace(s[i+1:i+end], d); err != nil {
			return nil, 0, err
		}
		hasBrace = true
		i += end + 1
	}

	// N$
	if j := scanDigits(s, i); j > i && j < len(s) && s[j] == '$' {
		if hasBrace {
			return nil, 0, fmt.Errorf("'{...}' cannot be combined with N$")
		}
		n, err := strconv.Atoi(s[i:j])
		if err != nil || n < 1 {
			return nil, 0, fmt.Errorf("invalid variable index %q", s[i:j])
		}
		d.Kind = Var
		d.Index = n
		i = j + 1
	}

	// flags
	for i < len(s) {
		switch s[i] {
		case '0':
			d.Zero = true
		case '-':
			d.Minus = true
		case '+':
			d.Plus = true
		default:
			goto width
		}
		i++
	}
width:
	if j := scanDigits(s, i); j > i {
		w, err := strconv.Atoi(s[i:j])
		if err != nil {
			return nil, 0, fmt.Errorf("invalid width %q", s[i:j])
		}
		d.Width = w
		i = j
	}

	// .prec
	if i < len(s) && s[i] == '.' {
		j := scanDigits(s, i+1)
		if j == i+1 {
			return nil, 0, fmt.Errorf("missing precision after '.'")
		}
		pr, err := strconv.Atoi(s[i+1 : j])
		if err != nil {
			return nil, 0, fmt.Errorf("invalid precision %q", s[i+1:j])
		}
		d.Prec = pr
		i = j
	}

	if i >= len(s) {
		return nil, 0, fmt.Errorf("missing verb (d, c, f)")
	}
	d.Verb = s[i]
	i++

	switch d.Verb {
	case 'd', 'c':
		if d.Prec >= 0 {
			return nil, 0, fmt.Errorf("precision is only allowed with %%f")
		}
		if d.Kind == Seq && (!isInt(d.Start) || !isInt(d.Interval)) {
			return nil, 0, fmt.Errorf("%%%c requires integer start and interval", d.Verb)
		}
	case 'f':
	default:
		return nil, 0, fmt.Errorf("unknown verb %q (use d, c, f)", d.Verb)
	}
	if d.Verb == 'c' && d.Width == 0 {
		return nil, 0, fmt.Errorf("%%c width must be at least 1")
	}
	return d, i, nil
}

func parseBrace(body string, d *Directive) error {
	parts := strings.Split(body, ",")
	if len(parts) > 2 {
		return fmt.Errorf("'{...}' takes at most 2 values: start, interval")
	}
	vals := make([]float64, len(parts))
	for k, part := range parts {
		part = strings.TrimSpace(part)
		v, err := strconv.ParseFloat(part, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("invalid number %q in '{...}'", part)
		}
		vals[k] = v
	}
	d.Start = vals[0]
	if len(vals) == 2 {
		d.Interval = vals[1]
	}
	return nil
}

func scanDigits(s string, i int) int {
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i
}

func isInt(f float64) bool {
	return f == math.Trunc(f) && math.Abs(f) <= 1<<53
}
