// Package sorter orders filenames the way the Ubuntu file manager (Nautilus)
// does. Nautilus sorts by GLib's g_utf8_collate_key_for_filename; this
// package rebuilds that key byte for byte:
//
//   - '.' and ASCII digit runs are special-cased; other text is passed
//     through locale collation (g_utf8_collate_key: NFKC + wcsxfrm)
//   - a dot becomes SENTINEL "\1", so short dot-delimited parts sort first
//   - a number becomes SENTINEL "\2" + (d-1) ':' + digits, so it compares
//     by value; leading-zero counts are appended at the very end
//   - keys are compared bytewise; final tie-break: raw name bytes
//
// On Linux with cgo, text keys come from glibc's wcsxfrm in the current
// locale, matching Nautilus exactly. Otherwise x/text/collate is used as an
// approximation.
package sorter

import (
	"bytes"
	"os"
	"slices"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

const sentinel = "\x01\x01\x01"

// textKeyFunc returns the collation key of a text segment.
type textKeyFunc func(string) []byte

// Sort sorts names in place like Nautilus in the current locale.
func Sort(names []string) {
	if tk := systemTextKey(); tk != nil {
		sortWith(names, tk)
		return
	}
	SortWith(names, LocaleTag())
}

// SortWith sorts names in place using x/text collation for tag
// (punctuation shifted, as in glibc locales).
func SortWith(names []string, tag language.Tag) {
	if ext, err := language.ParseExtension("u-ka-shifted"); err == nil {
		if t, err := language.Raw.Compose(tag, ext); err == nil {
			tag = t
		}
	}
	c := collate.New(tag)
	var buf collate.Buffer
	sortWith(names, func(s string) []byte {
		buf.Reset()
		return bytes.Clone(c.KeyFromString(&buf, norm.NFKC.String(s)))
	})
}

func sortWith(names []string, text textKeyFunc) {
	keys := make(map[string][]byte, len(names))
	for _, n := range names {
		if _, ok := keys[n]; !ok {
			keys[n] = buildKey(n, text)
		}
	}
	slices.SortStableFunc(names, func(a, b string) int {
		if d := bytes.Compare(keys[a], keys[b]); d != 0 {
			return d
		}
		return strings.Compare(a, b)
	})
}

// buildKey builds the g_utf8_collate_key_for_filename key of name.
func buildKey(name string, text textKeyFunc) []byte {
	var result, appendix []byte
	prev, p, end := 0, 0, len(name)

	for ; p < end; p++ {
		switch c := name[p]; {
		case c == '.':
			if prev != p {
				result = append(result, text(name[prev:p])...)
			}
			result = append(result, sentinel+"\x01"...)
			prev = p + 1

		case c >= '0' && c <= '9':
			if prev != p {
				result = append(result, text(name[prev:p])...)
			}
			result = append(result, sentinel+"\x02"...)
			prev = p

			var leadingZeros, digits int
			if c == '0' {
				leadingZeros = 1
			} else {
				digits = 1
			}
			for p++; p < end; p++ {
				d := name[p]
				if d == '0' && digits == 0 {
					leadingZeros++
				} else if d >= '0' && d <= '9' {
					digits++
				} else {
					// count an all-zero sequence as one digit plus leading zeros
					if digits == 0 {
						digits++
						leadingZeros--
					}
					break
				}
			}
			for ; digits > 1; digits-- {
				result = append(result, ':')
			}
			if leadingZeros > 0 {
				appendix = append(appendix, byte(leadingZeros))
				prev += leadingZeros
			}
			result = append(result, name[prev:p]...)
			prev = p
			p-- // the outer loop advances again
		}
	}
	if prev != p {
		result = append(result, text(name[prev:p])...)
	}
	return append(result, appendix...)
}

// LocaleTag returns the collation language from LC_ALL, LC_COLLATE or LANG.
// C/POSIX or unparsable values fall back to the root collation.
func LocaleTag() language.Tag {
	for _, env := range []string{"LC_ALL", "LC_COLLATE", "LANG"} {
		v := os.Getenv(env)
		if v == "" {
			continue
		}
		if i := strings.IndexAny(v, ".@"); i >= 0 {
			v = v[:i]
		}
		if v == "C" || v == "POSIX" {
			return language.Und
		}
		if t, err := language.Parse(strings.ReplaceAll(v, "_", "-")); err == nil {
			return t
		}
		return language.Und
	}
	return language.Und
}
