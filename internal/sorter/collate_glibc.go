//go:build linux && cgo

package sorter

/*
#include <locale.h>
#include <stdlib.h>
#include <wchar.h>

static void init_collate(void) { setlocale(LC_COLLATE, ""); }
*/
import "C"

import (
	"sync"

	"golang.org/x/text/unicode/norm"
)

var initOnce sync.Once

// systemTextKey returns GLib's g_utf8_collate_key: NFKC, glibc wcsxfrm in
// the current locale, each wide char re-encoded as (extended) UTF-8.
func systemTextKey() textKeyFunc {
	initOnce.Do(func() { C.init_collate() })
	return glibcKey
}

func glibcKey(s string) []byte {
	runes := []rune(norm.NFKC.String(s))
	src := make([]C.wchar_t, len(runes)+1)
	for i, r := range runes {
		src[i] = C.wchar_t(r)
	}
	n := C.wcsxfrm(nil, &src[0], 0)
	dst := make([]C.wchar_t, n+1)
	C.wcsxfrm(&dst[0], &src[0], n+1)

	out := make([]byte, 0, int(n)*2)
	for _, w := range dst[:n] {
		out = appendExtUTF8(out, uint32(w))
	}
	return out
}

// appendExtUTF8 mirrors GLib's utf8_encode, which allows values up to
// 0x7FFFFFFF (up to 6 bytes), unlike strict UTF-8.
func appendExtUTF8(b []byte, c uint32) []byte {
	var first byte
	var n int
	switch {
	case c < 0x80:
		return append(b, byte(c))
	case c < 0x800:
		first, n = 0xc0, 2
	case c < 0x10000:
		first, n = 0xe0, 3
	case c < 0x200000:
		first, n = 0xf0, 4
	case c < 0x4000000:
		first, n = 0xf8, 5
	default:
		first, n = 0xfc, 6
	}
	buf := make([]byte, n)
	for i := n - 1; i > 0; i-- {
		buf[i] = byte(c&0x3f) | 0x80
		c >>= 6
	}
	buf[0] = byte(c) | first
	return append(b, buf...)
}
