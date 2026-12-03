// Package numtheory implements the integer helpers used by the gcdlcm
// command: greatest common divisor, least common multiple, and the
// pairwise combination of both.
package numtheory

import (
	"errors"
	"math"
)

// Sentinel errors returned by the helpers in this package.
var (
	ErrEmpty    = errors.New("numtheory: at least one operand is required")
	ErrOverflow = errors.New("numtheory: result does not fit in int64")
)

// Abs returns the absolute value of v.
func Abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// GCD returns the greatest common divisor of a and b. GCD(0, 0) is 0.
func GCD(a, b int64) int64 {
	a, b = Abs(a), Abs(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// GCDAll folds GCD over nums. An empty slice yields ErrEmpty.
func GCDAll(nums []int64) (int64, error) {
	if len(nums) == 0 {
		return 0, ErrEmpty
	}
	acc := int64(0)
	for _, n := range nums {
		acc = GCD(acc, n)
	}
	return acc, nil
}

// LCM returns the least common multiple of a and b. A zero operand makes
// the result zero; an int64 overflow is reported as ErrOverflow.
func LCM(a, b int64) (int64, error) {
	a, b = Abs(a), Abs(b)
	if a == 0 || b == 0 {
		return 0, nil
	}
	scaled := a / GCD(a, b)
	if scaled > math.MaxInt64/b {
		return 0, ErrOverflow
	}
	return scaled * b, nil
}

// LCMAll folds LCM over nums. An empty slice yields ErrEmpty.
func LCMAll(nums []int64) (int64, error) {
	if len(nums) == 0 {
		return 0, ErrEmpty
	}
	acc := int64(1)
	for _, n := range nums {
		next, err := LCM(acc, n)
		if err != nil {
			return 0, err
		}
		acc = next
	}
	return acc, nil
}

// Pair holds a two-operand result.
type Pair struct {
	A   int64 `json:"a"`
	B   int64 `json:"b"`
	GCD int64 `json:"gcd"`
	LCM int64 `json:"lcm"`
}

// Pairs combines consecutive operands, two at a time. A trailing operand
// without a partner is combined with itself. An empty slice yields ErrEmpty.
func Pairs(nums []int64) ([]Pair, error) {
	if len(nums) == 0 {
		return nil, ErrEmpty
	}
	out := make([]Pair, 0, (len(nums)+1)/2)
	for i := 0; i < len(nums); i += 2 {
		b := nums[i]
		if i+1 < len(nums) {
			b = nums[i+1]
		}
		l, err := LCM(nums[i], b)
		if err != nil {
			return nil, err
		}
		out = append(out, Pair{A: nums[i], B: b, GCD: GCD(nums[i], b), LCM: l})
	}
	return out, nil
}
