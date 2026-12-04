// Command gcdlcm folds a list of integers into a greatest common divisor
// and a least common multiple, either over the whole list or pairwise.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/evundv/gcdlcm-cli/internal/numtheory"
)

const usageText = `usage: gcdlcm [flags] <int> [<int> ...]

Folds the operands with the Euclidean algorithm and reports the greatest
common divisor together with the least common multiple.

Flags:
  -json    encode the report as indented JSON
  -pairs   combine consecutive operands two at a time
  -sep s   separator used between operands in text output (default " ")`

// report is the JSON shape written when -json is set.
type report struct {
	Operands []int64   `json:"operands"`
	GCD      int64     `json:"gcd"`
	LCM      int64     `json:"lcm"`
	Pairs    []pairOut `json:"pairs,omitempty"`
}

// pairOut mirrors numtheory.Pair for encoding.
type pairOut struct {
	A   int64 `json:"a"`
	B   int64 `json:"b"`
	GCD int64 `json:"gcd"`
	LCM int64 `json:"lcm"`
}

func joinInts(nums []int64, sep string) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.FormatInt(n, 10)
	}
	return strings.Join(parts, sep)
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gcdlcm", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, usageText)
	}
	asJSON := fs.Bool("json", false, "encode the report as indented JSON")
	pairwise := fs.Bool("pairs", false, "combine consecutive operands two at a time")
	sep := fs.String("sep", " ", "separator between operands in text output")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(stderr, "gcdlcm: at least one integer is required")
		fs.Usage()
		return 2
	}

	nums := make([]int64, 0, fs.NArg())
	for _, raw := range fs.Args() {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			fmt.Fprintf(stderr, "gcdlcm: %q is not a base-10 integer\n", raw)
			return 1
		}
		nums = append(nums, v)
	}

	g, err := numtheory.GCDAll(nums)
	if err != nil {
		fmt.Fprintf(stderr, "gcdlcm: %v\n", err)
		return 1
	}
	l, err := numtheory.LCMAll(nums)
	if err != nil {
		fmt.Fprintf(stderr, "gcdlcm: %v\n", err)
		return 1
	}
	rep := report{Operands: nums, GCD: g, LCM: l}
	if *pairwise {
		pairs, err := numtheory.Pairs(nums)
		if err != nil {
			fmt.Fprintf(stderr, "gcdlcm: %v\n", err)
			return 1
		}
		for _, p := range pairs {
			rep.Pairs = append(rep.Pairs, pairOut{A: p.A, B: p.B, GCD: p.GCD, LCM: p.LCM})
		}
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintf(stderr, "gcdlcm: %v\n", err)
			return 1
		}
		return 0
	}
	if *pairwise {
		for _, p := range rep.Pairs {
			fmt.Fprintf(stdout, "%d%s%d -> gcd %d lcm %d\n", p.A, *sep, p.B, p.GCD, p.LCM)
		}
		return 0
	}
	fmt.Fprintf(stdout, "operands: %s\n", joinInts(nums, *sep))
	fmt.Fprintf(stdout, "gcd: %d\n", rep.GCD)
	fmt.Fprintf(stdout, "lcm: %d\n", rep.LCM)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
