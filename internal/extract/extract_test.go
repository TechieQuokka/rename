package extract

import (
	"reflect"
	"testing"
)

func TestNumbers(t *testing.T) {
	tests := []struct {
		in   string
		want []int64
	}{
		{"s1_image0001", []int64{1, 1}},
		{"s2_image0003", []int64{2, 3}},
		{"cover", nil},
		{"0000", []int64{0}},
		{"a12b345c6", []int64{12, 345, 6}},
		{"사진_007", []int64{7}},
	}
	for _, tt := range tests {
		got, err := Numbers(tt.in)
		if err != nil {
			t.Fatalf("%q: %v", tt.in, err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%q: got %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestNumbersOverflow(t *testing.T) {
	if _, err := Numbers("x99999999999999999999"); err == nil {
		t.Fatal("expected overflow error")
	}
}
