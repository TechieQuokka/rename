package sorter

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

func check(t *testing.T, want []string) {
	t.Helper()
	for seed := range uint64(5) {
		got := slices.Clone(want)
		r := rand.New(rand.NewPCG(seed, seed))
		r.Shuffle(len(got), func(i, j int) { got[i], got[j] = got[j], got[i] })
		SortWith(got, language.English)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got  %q\nwant %q", got, want)
		}
	}
}

func TestNumeric(t *testing.T) {
	check(t, []string{"1.jpg", "2.jpg", "9.jpg", "10.jpg", "11.jpg", "100.jpg"})
}

func TestLeadingZeros(t *testing.T) {
	check(t, []string{"a1.jpg", "a01.jpg", "a001.jpg", "a2.jpg"})
}

func TestCaseInsensitive(t *testing.T) {
	check(t, []string{"apple.jpg", "Banana.jpg", "cherry.jpg"})
}

func TestDotFirst(t *testing.T) {
	check(t, []string{"a.jpg", "a_1.jpg", "ab.jpg"})
}

func TestSeasons(t *testing.T) {
	check(t, []string{
		"s1_image0001.jpg", "s1_image0002.jpg",
		"s2_image0001.jpg", "s2_image0002.jpg", "s2_image0003.jpg",
		"s10_image0001.jpg",
	})
}

func TestNFCEquivalence(t *testing.T) {
	nfc := "사진2.jpg"
	nfd := norm.NFD.String("사진1.jpg")
	got := []string{nfc, nfd}
	SortWith(got, language.Korean)
	if got[0] != nfd {
		t.Fatalf("NFD name not normalized: %q", got)
	}
}

func TestDeterministicTieBreak(t *testing.T) {
	a := norm.NFD.String("가.jpg")
	b := "가.jpg"
	x := []string{a, b}
	y := []string{b, a}
	SortWith(x, language.Korean)
	SortWith(y, language.Korean)
	if !reflect.DeepEqual(x, y) {
		t.Fatalf("not deterministic: %q vs %q", x, y)
	}
}

func TestLocaleTag(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_COLLATE", "")
	t.Setenv("LANG", "ko_KR.UTF-8")
	if got := LocaleTag(); got != language.MustParse("ko-KR") {
		t.Errorf("got %v", got)
	}
	t.Setenv("LC_ALL", "C")
	if got := LocaleTag(); got != language.Und {
		t.Errorf("C: got %v", got)
	}
}
