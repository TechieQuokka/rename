//go:build !(linux && cgo)

package sorter

// systemTextKey is unavailable without glibc; Sort falls back to x/text.
func systemTextKey() textKeyFunc { return nil }
