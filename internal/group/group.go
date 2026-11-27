// Package group classifies files by type and picks the target group.
package group

import (
	"fmt"
	"path"
	"strings"
)

// Type is a file category.
type Type string

const (
	Image    Type = "image"
	Video    Type = "video"
	Audio    Type = "audio"
	Subtitle Type = "subtitle"
	PDF      Type = "pdf"
	Ebook    Type = "ebook"
	Document Type = "document"
	Text     Type = "text"
	Archive  Type = "archive"
	Other    Type = "other"
)

// Priority lists types in tie-break order. Other is never auto-selected.
var Priority = []Type{Image, Video, Audio, Subtitle, PDF, Ebook, Document, Text, Archive, Other}

// Extensions maps each type to its extensions (lowercase, without dot).
var Extensions = map[Type][]string{
	Image:    {"jpg", "jpeg", "png", "gif", "webp", "bmp", "tiff", "heic", "avif"},
	Video:    {"mp4", "mkv", "avi", "mov", "wmv", "webm", "flv", "m4v"},
	Audio:    {"mp3", "flac", "wav", "aac", "ogg", "m4a", "opus"},
	Subtitle: {"srt", "ass", "ssa", "vtt", "smi", "sub"},
	PDF:      {"pdf"},
	Ebook:    {"epub", "mobi", "azw3", "cbz", "cbr"},
	Document: {"doc", "docx", "hwp", "hwpx", "xls", "xlsx", "ppt", "pptx", "odt"},
	Text:     {"txt", "md", "nfo", "log"},
	Archive:  {"zip", "rar", "7z", "tar", "gz"},
}

var byExt = func() map[string]Type {
	m := map[string]Type{}
	for t, exts := range Extensions {
		for _, e := range exts {
			m[e] = t
		}
	}
	return m
}()

// Of returns the type of a filename by extension (case-insensitive).
func Of(name string) Type {
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
	if t, ok := byExt[ext]; ok {
		return t
	}
	return Other
}

// Parse validates a type name given by the user.
func Parse(s string) (Type, error) {
	t := Type(strings.ToLower(s))
	for _, p := range Priority {
		if p == t {
			return t, nil
		}
	}
	names := make([]string, len(Priority))
	for i, p := range Priority {
		names[i] = string(p)
	}
	return "", fmt.Errorf("unknown type %q (use %s)", s, strings.Join(names, ", "))
}

// Select returns the target type: forced if non-empty, otherwise the
// largest group among known types, ties resolved by Priority.
func Select(names []string, forced Type) (Type, error) {
	if forced != "" {
		return forced, nil
	}
	counts := map[Type]int{}
	for _, n := range names {
		counts[Of(n)]++
	}
	best, bestN := Type(""), 0
	for _, t := range Priority {
		if t == Other {
			continue
		}
		if counts[t] > bestN {
			best, bestN = t, counts[t]
		}
	}
	if best == "" {
		return "", fmt.Errorf("no files of a known type (use -t other)")
	}
	return best, nil
}

// Ignored reports whether a top-level name is always excluded
// (hidden files and OS metadata).
func Ignored(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch strings.ToLower(name) {
	case "thumbs.db", "desktop.ini", "__macosx":
		return true
	}
	return false
}
