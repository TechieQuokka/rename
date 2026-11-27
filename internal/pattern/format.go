package pattern

import (
	"fmt"
	"strings"
)

// Result is the rendered base name for one input, or the reason it was skipped.
type Result struct {
	Name string // base name without extension
	Skip string // non-empty if the input was skipped
}

type value struct {
	i int64   // d, c
	f float64 // f
}

// Render renders base names for inputs in order. vars[k] holds the numbers
// extracted from the k-th input's filename.
//
// Inputs lacking a referenced variable are skipped and do not consume a
// sequence number. Inputs whose %c value is not positive are skipped.
// It returns an error only for pattern-level failures (e.g. an explicit %c
// width too small for the values).
func (p *Pattern) Render(vars [][]int64) ([]Result, error) {
	dirs := p.Directives()
	results := make([]Result, len(vars))
	values := make([][]value, len(vars))
	maxVar := p.MaxVar()

	// Pass 1: compute values; assign sequence index only to eligible inputs.
	seq := 0
	for k, vs := range vars {
		if len(vs) < maxVar {
			results[k].Skip = fmt.Sprintf("missing $%d", len(vs)+1)
			continue
		}
		row := make([]value, len(dirs))
		for j, d := range dirs {
			row[j] = d.value(seq, vs)
		}
		values[k] = row
		seq++
	}

	// Pass 2: %c values must be positive.
	for k, row := range values {
		if row == nil {
			continue
		}
		for j, d := range dirs {
			if d.Verb == 'c' && row[j].i < 1 {
				results[k].Skip = "non-positive value for %c"
				values[k] = nil
				break
			}
		}
	}

	// Pass 3: fixed %c widths from the max value.
	cWidth := make([]int, len(dirs))
	for j, d := range dirs {
		if d.Verb != 'c' {
			continue
		}
		var hi int64
		for _, row := range values {
			if row != nil && row[j].i > hi {
				hi = row[j].i
			}
		}
		need := letterWidth(hi)
		switch {
		case d.Width < 0:
			cWidth[j] = need
		case d.Width < need:
			return nil, fmt.Errorf("%%c width %d is too small for value %d (needs %d)", d.Width, hi, need)
		default:
			cWidth[j] = d.Width
		}
	}

	// Pass 4: render.
	for k, row := range values {
		if row == nil {
			continue
		}
		var b strings.Builder
		j := 0
		for _, t := range p.tokens {
			if t.dir == nil {
				b.WriteString(t.lit)
				continue
			}
			b.WriteString(t.dir.format(row[j], cWidth[j]))
			j++
		}
		results[k].Name = b.String()
	}
	return results, nil
}

func (d *Directive) value(seq int, vars []int64) value {
	if d.Kind == Var {
		n := vars[d.Index-1]
		return value{i: n, f: float64(n)}
	}
	f := d.Start + float64(seq)*d.Interval
	return value{i: int64(d.Start) + int64(seq)*int64(d.Interval), f: f}
}

func (d *Directive) format(v value, cWidth int) string {
	switch d.Verb {
	case 'c':
		return letters(v.i-1, cWidth)
	case 'f':
		return fmt.Sprintf(d.spec(), v.f)
	default:
		return fmt.Sprintf(d.spec(), v.i)
	}
}

// spec builds the Go fmt verb for d and f.
func (d *Directive) spec() string {
	var b strings.Builder
	b.WriteByte('%')
	if d.Minus {
		b.WriteByte('-')
	}
	if d.Plus {
		b.WriteByte('+')
	}
	if d.Zero {
		b.WriteByte('0')
	}
	if d.Width >= 0 {
		fmt.Fprintf(&b, "%d", d.Width)
	}
	if d.Prec >= 0 {
		fmt.Fprintf(&b, ".%d", d.Prec)
	}
	b.WriteByte(d.Verb)
	return b.String()
}

// letterWidth returns the number of letters needed to write values 1..hi.
func letterWidth(hi int64) int {
	w := 1
	for capacity := int64(26); hi > capacity; capacity *= 26 {
		w++
		if capacity > (1<<62)/26 {
			break
		}
	}
	return w
}

// letters writes n (0-based) in base 26 using a–z, left-padded with 'a' to width w.
func letters(n int64, w int) string {
	buf := make([]byte, w)
	for i := w - 1; i >= 0; i-- {
		buf[i] = byte('a' + n%26)
		n /= 26
	}
	return string(buf)
}
