// Package extract pulls numbers out of filenames.
package extract

import (
	"fmt"
	"strconv"
)

// Numbers returns the ASCII digit runs in s, left to right, as integers.
// Leading zeros are dropped ("0001" → 1).
func Numbers(s string) ([]int64, error) {
	var out []int64
	for i := 0; i < len(s); {
		if !isDigit(s[i]) {
			i++
			continue
		}
		j := i
		for j < len(s) && isDigit(s[j]) {
			j++
		}
		n, err := strconv.ParseInt(s[i:j], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("number out of range: %s", s[i:j])
		}
		out = append(out, n)
		i = j
	}
	return out, nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
