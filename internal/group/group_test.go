package group

import "testing"

func TestOf(t *testing.T) {
	tests := map[string]Type{
		"a.JPG": Image, "b.mkv": Video, "c.smi": Subtitle, "d.pdf": PDF,
		"e.hwp": Document, "README.md": Text, "f.xyz": Other, "noext": Other,
	}
	for name, want := range tests {
		if got := Of(name); got != want {
			t.Errorf("Of(%q) = %s, want %s", name, got, want)
		}
	}
}

func TestSelect(t *testing.T) {
	tests := []struct {
		names []string
		want  Type
	}{
		{[]string{"1.jpg", "2.png", "3.jpeg", "README.md"}, Image},
		{[]string{"1.mp4", "2.jpg"}, Image},             // tie → priority
		{[]string{"1.srt", "2.srt", "3.mp4"}, Subtitle}, // majority wins
		{[]string{"a.xyz", "b.xyz", "c.txt"}, Text},     // other never auto
	}
	for _, tt := range tests {
		got, err := Select(tt.names, "")
		if err != nil || got != tt.want {
			t.Errorf("Select(%v) = %s, %v; want %s", tt.names, got, err, tt.want)
		}
	}
	if _, err := Select([]string{"a.xyz"}, ""); err == nil {
		t.Error("expected error when only other")
	}
	if got, _ := Select([]string{"a.xyz"}, Other); got != Other {
		t.Error("forced other not honored")
	}
}

func TestParse(t *testing.T) {
	if got, err := Parse("Image"); err != nil || got != Image {
		t.Errorf("Parse(Image) = %s, %v", got, err)
	}
	if _, err := Parse("photo"); err == nil {
		t.Error("expected error")
	}
}

func TestIgnored(t *testing.T) {
	for _, n := range []string{".DS_Store", ".hidden", "Thumbs.db", "desktop.ini", "__MACOSX"} {
		if !Ignored(n) {
			t.Errorf("%q should be ignored", n)
		}
	}
	if Ignored("a.jpg") {
		t.Error("a.jpg should not be ignored")
	}
}
