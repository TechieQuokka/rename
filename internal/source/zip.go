package source

import (
	"archive/zip"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/korean"
)

const (
	flagUTF8         = 0x800
	extraUnicodePath = 0x7075 // Info-ZIP Unicode Path Extra Field
)

type zipSource struct {
	path string
}

func (z *zipSource) Label() string { return filepath.Base(z.path) }

func (z *zipSource) List() (*Listing, error) {
	r, err := zip.OpenReader(z.path)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	l := &Listing{}
	seenFile := map[string]bool{}
	seenDir := map[string]bool{}
	for _, f := range r.File {
		name := decodeName(f)
		top, nested := splitTop(name)
		if top == "" {
			continue
		}
		if nested {
			l.Nested = true
			if !seenDir[top] {
				seenDir[top] = true
				l.Occupied = append(l.Occupied, top)
			}
			continue
		}
		if seenFile[top] {
			return nil, fmt.Errorf("%s: duplicate entry %q", z.Label(), top)
		}
		seenFile[top] = true
		l.Files = append(l.Files, top)
	}
	return l, nil
}

// Apply rewrites the archive into a temp file next to it, then atomically
// replaces the original. Entry data is copied raw (no recompression).
// All entry names are written as UTF-8.
func (z *zipSource) Apply(changes []Change) (err error) {
	rename := make(map[string]string, len(changes))
	for _, c := range changes {
		rename[c.From] = c.To
	}

	st, err := os.Stat(z.path)
	if err != nil {
		return err
	}
	r, err := zip.OpenReader(z.path)
	if err != nil {
		return err
	}
	defer r.Close()

	tmp, err := os.CreateTemp(filepath.Dir(z.path), "."+filepath.Base(z.path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()

	w := zip.NewWriter(tmp)
	if err := w.SetComment(r.Comment); err != nil {
		return err
	}
	for _, f := range r.File {
		name := decodeName(f)
		if _, nested := splitTop(name); !nested {
			if to, ok := rename[name]; ok {
				name = to
			}
		}
		hdr := f.FileHeader
		setUTF8Name(&hdr, name, decodeText(f.Comment, f.Flags))

		src, err := f.OpenRaw()
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		dst, err := w.CreateRaw(&hdr)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if _, err := io.Copy(dst, src); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	if err := tmp.Chmod(st.Mode().Perm()); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), z.path)
}

// splitTop returns the first path component and whether the entry lies
// below the top level (directories count as below).
func splitTop(name string) (top string, nested bool) {
	name = strings.TrimLeft(name, "/\\")
	if i := strings.IndexAny(name, "/\\"); i >= 0 {
		return name[:i], true
	}
	return name, false
}

// decodeName returns the entry name as UTF-8:
//  1. UTF-8 flag set → as is
//  2. valid Unicode Path extra field → its name
//  3. valid UTF-8 → as is
//  4. otherwise CP949
func decodeName(f *zip.File) string {
	if f.Flags&flagUTF8 != 0 {
		return f.Name
	}
	if u, ok := unicodePath(f.Extra, f.Name); ok {
		return u
	}
	return decodeText(f.Name, f.Flags)
}

func decodeText(s string, flags uint16) string {
	if flags&flagUTF8 != 0 || utf8.ValidString(s) {
		return s
	}
	out, err := korean.EUCKR.NewDecoder().String(s) // EUCKR decoder handles CP949
	if err != nil {
		return s
	}
	return out
}

// unicodePath parses the Info-ZIP Unicode Path extra field.
// It is used only if its CRC matches the raw header name.
func unicodePath(extra []byte, raw string) (string, bool) {
	for len(extra) >= 4 {
		id := binary.LittleEndian.Uint16(extra[0:2])
		size := int(binary.LittleEndian.Uint16(extra[2:4]))
		if 4+size > len(extra) {
			return "", false
		}
		body := extra[4 : 4+size]
		extra = extra[4+size:]
		if id != extraUnicodePath || len(body) < 5 || body[0] != 1 {
			continue
		}
		if binary.LittleEndian.Uint32(body[1:5]) != crc32.ChecksumIEEE([]byte(raw)) {
			return "", false
		}
		name := string(body[5:])
		if !utf8.ValidString(name) {
			return "", false
		}
		return name, true
	}
	return "", false
}

// setUTF8Name sets a UTF-8 name and comment, marks the UTF-8 flag when
// needed, and drops a stale Unicode Path extra field.
//
// Ubuntu's unzip ignores the UTF-8 flag for DOS/Windows-host entries and
// applies an OEM code page conversion, garbling the name. Such entries are
// therefore rewritten as Unix-host entries with equivalent permissions.
func setUTF8Name(h *zip.FileHeader, name, comment string) {
	h.Name = name
	h.Comment = comment
	h.NonUTF8 = false
	if !isASCII(name) || !isASCII(comment) {
		h.Flags |= flagUTF8
		if isDOSHost(h.CreatorVersion >> 8) {
			mode := h.Mode()
			perm := os.FileMode(0o644)
			if mode.IsDir() {
				perm = 0o755
			}
			if mode&0o200 == 0 { // read-only attribute
				perm &^= 0o222
			}
			h.SetMode(mode&^os.ModePerm | perm)
		}
	}
	h.Extra = stripExtra(h.Extra, extraUnicodePath)
}

// isDOSHost reports whether a "version made by" host uses DOS attributes
// (FAT, NTFS, VFAT).
func isDOSHost(host uint16) bool {
	return host == 0 || host == 11 || host == 14
}

func stripExtra(extra []byte, drop uint16) []byte {
	var out []byte
	for len(extra) >= 4 {
		size := int(binary.LittleEndian.Uint16(extra[2:4]))
		if 4+size > len(extra) {
			out = append(out, extra...)
			break
		}
		if binary.LittleEndian.Uint16(extra[0:2]) != drop {
			out = append(out, extra[:4+size]...)
		}
		extra = extra[4+size:]
	}
	return out
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}
