package source

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/text/encoding/korean"
)

func touch(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDirListAndApply(t *testing.T) {
	dir := t.TempDir()
	touch(t, dir, "1.jpg", "2.jpg", "3.jpg")
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	src, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	l, err := src.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Files) != 3 || !slices.Equal(l.Occupied, []string{"sub"}) {
		t.Fatalf("listing %+v", l)
	}

	// Rotate: 1→2, 2→3, 3→1 (cycle).
	err = src.Apply([]Change{{"1.jpg", "2.jpg"}, {"2.jpg", "3.jpg"}, {"3.jpg", "1.jpg"}})
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"2.jpg": "1.jpg", "3.jpg": "2.jpg", "1.jpg": "3.jpg"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(b) != content {
			t.Errorf("%s: got %q, %v; want %q", name, b, err, content)
		}
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 4 {
		t.Errorf("leftover temp files: %v", entries)
	}
}

func TestDirApplyRollback(t *testing.T) {
	dir := t.TempDir()
	touch(t, dir, "a.jpg", "b.jpg")
	src, _ := Open(dir)
	// Second change targets a missing source → must roll back the first.
	err := src.Apply([]Change{{"a.jpg", "x.jpg"}, {"missing.jpg", "y.jpg"}})
	if err == nil {
		t.Fatal("expected error")
	}
	for _, n := range []string{"a.jpg", "b.jpg"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Errorf("%s not restored: %v", n, err)
		}
	}
}

func cp949(t *testing.T, s string) string {
	t.Helper()
	b, err := korean.EUCKR.NewEncoder().String(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type entry struct {
	name    string
	nonUTF8 bool
	method  uint16
}

func writeZip(t *testing.T, path string, entries []entry) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for _, e := range entries {
		hw, err := w.CreateHeader(&zip.FileHeader{Name: e.name, NonUTF8: e.nonUTF8, Method: e.method})
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(hw, "data:"+e.name)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
}

func readZip(t *testing.T, path string) map[string]string {
	t.Helper()
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	out := map[string]string{}
	for _, f := range r.File {
		if !isASCII(f.Name) {
			if f.Flags&flagUTF8 == 0 {
				t.Errorf("%q written without UTF-8 flag", f.Name)
			}
			if host := f.CreatorVersion >> 8; host != 3 {
				t.Errorf("%q host %d, want Unix (3)", f.Name, host)
			}
			if f.Mode().Perm() != 0o644 {
				t.Errorf("%q mode %v, want 0644", f.Name, f.Mode())
			}
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc) // also verifies CRC
		rc.Close()
		if err != nil {
			t.Fatalf("%s: %v", f.Name, err)
		}
		out[f.Name] = string(b)
	}
	return out
}

func TestZipListAndApply(t *testing.T) {
	path := filepath.Join(t.TempDir(), "photos.zip")
	writeZip(t, path, []entry{
		{name: cp949(t, "사진1.jpg"), nonUTF8: true, method: zip.Deflate},
		{name: "사진2.jpg", method: zip.Store},
		{name: "sub/inner.jpg", method: zip.Deflate},
	})
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}

	src, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	l, err := src.List()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(l.Files, []string{"사진1.jpg", "사진2.jpg"}) || !l.Nested {
		t.Fatalf("listing %+v", l)
	}

	if err := src.Apply([]Change{{"사진1.jpg", "여행_01.jpg"}, {"사진2.jpg", "여행_02.jpg"}}); err != nil {
		t.Fatal(err)
	}
	got := readZip(t, path)
	want := map[string]string{
		"여행_01.jpg":     "data:" + cp949(t, "사진1.jpg"),
		"여행_02.jpg":     "data:사진2.jpg",
		"sub/inner.jpg": "data:sub/inner.jpg",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q want %q", k, got[k], v)
		}
	}
	st, _ := os.Stat(path)
	if st.Mode().Perm() != 0o600 {
		t.Errorf("mode not preserved: %v", st.Mode())
	}
	if matches, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".*.tmp")); len(matches) > 0 {
		t.Errorf("leftover temp: %v", matches)
	}
}

func TestZipDuplicate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d.zip")
	writeZip(t, path, []entry{{name: "a.jpg"}, {name: "a.jpg"}})
	src, _ := Open(path)
	if _, err := src.List(); err == nil {
		t.Fatal("expected duplicate error")
	}
}

func TestOpenUnsupported(t *testing.T) {
	dir := t.TempDir()
	touch(t, dir, "a.txt")
	if _, err := Open(filepath.Join(dir, "a.txt")); err == nil {
		t.Fatal("expected error")
	}
}

func TestUnicodePathExtra(t *testing.T) {
	raw := "???.jpg"
	name := "한글.jpg"
	body := []byte{1, 0, 0, 0, 0}
	crc := crc32IEEE(raw)
	body[1], body[2], body[3], body[4] = byte(crc), byte(crc>>8), byte(crc>>16), byte(crc>>24)
	body = append(body, name...)
	extra := append([]byte{0x75, 0x70, byte(len(body)), 0}, body...)
	if got, ok := unicodePath(extra, raw); !ok || got != name {
		t.Fatalf("got %q %v", got, ok)
	}
	if _, ok := unicodePath(extra, "other"); ok {
		t.Fatal("CRC mismatch must be rejected")
	}
	if len(stripExtra(extra, extraUnicodePath)) != 0 {
		t.Fatal("strip failed")
	}
}
