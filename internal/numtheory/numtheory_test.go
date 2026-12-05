package numtheory

import (
	"errors"
	"math"
	"testing"
)

func TestGCD(t *testing.T) {
	cases := []struct {
		name string
		a    int64
		b    int64
		want int64
	}{
		{"coprime", 9, 28, 1},
		{"shared factor", 12, 18, 6},
		{"zero pair", 0, 0, 0},
		{"zero and value", 0, 21, 21},
		{"mixed signs", -12, 18, 6},
		{"both negative", -8, -12, 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := GCD(tc.a, tc.b); got != tc.want {
				t.Fatalf("GCD(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestGCDAll(t *testing.T) {
	got, err := GCDAll([]int64{12, 18, 24})
	if err != nil {
		t.Fatalf("GCDAll returned error: %v", err)
	}
	if got != 6 {
		t.Fatalf("GCDAll = %d, want 6", got)
	}
	if _, err := GCDAll(nil); !errors.Is(err, ErrEmpty) {
		t.Fatalf("GCDAll(nil) error = %v, want ErrEmpty", err)
	}
}

func TestLCM(t *testing.T) {
	cases := []struct {
		a    int64
		b    int64
		want int64
	}{
		{12, 18, 36},
		{7, 13, 91},
		{0, 5, 0},
		{-4, 6, 12},
	}
	for _, tc := range cases {
		got, err := LCM(tc.a, tc.b)
		if err != nil {
			t.Fatalf("LCM(%d, %d) returned error: %v", tc.a, tc.b, err)
		}
		if got != tc.want {
			t.Fatalf("LCM(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestLCMOverflow(t *testing.T) {
	if _, err := LCM(math.MaxInt64, math.MaxInt64-2); !errors.Is(err, ErrOverflow) {
		t.Fatalf("LCM overflow error = %v, want ErrOverflow", err)
	}
}

func TestLCMAll(t *testing.T) {
	got, err := LCMAll([]int64{4, 6, 10})
	if err != nil {
		t.Fatalf("LCMAll returned error: %v", err)
	}
	if got != 60 {
		t.Fatalf("LCMAll = %d, want 60", got)
	}
	if _, err := LCMAll([]int64{}); !errors.Is(err, ErrEmpty) {
		t.Fatalf("LCMAll(empty) error = %v, want ErrEmpty", err)
	}
}

func TestPairs(t *testing.T) {
	pairs, err := Pairs([]int64{12, 18, 24})
	if err != nil {
		t.Fatalf("Pairs returned error: %v", err)
	}
	want := []Pair{
		{A: 12, B: 18, GCD: 6, LCM: 36},
		{A: 24, B: 24, GCD: 24, LCM: 24},
	}
	if len(pairs) != len(want) {
		t.Fatalf("len(pairs) = %d, want %d", len(pairs), len(want))
	}
	for i := range want {
		if pairs[i] != want[i] {
			t.Fatalf("pairs[%d] = %+v, want %+v", i, pairs[i], want[i])
		}
	}
	if _, err := Pairs(nil); !errors.Is(err, ErrEmpty) {
		t.Fatalf("Pairs(nil) error = %v, want ErrEmpty", err)
	}
}
