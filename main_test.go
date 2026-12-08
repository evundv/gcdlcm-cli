package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func execCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRunText(t *testing.T) {
	code, out, stderr := execCLI(t, "12", "18", "24")
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (stderr %q)", code, stderr)
	}
	for _, want := range []string{"operands: 12 18 24", "gcd: 6", "lcm: 72"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q is missing %q", out, want)
		}
	}
}

func TestRunSeparator(t *testing.T) {
	code, out, _ := execCLI(t, "-sep", ", ", "12", "18")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(out, "operands: 12, 18") {
		t.Fatalf("output %q does not use the custom separator", out)
	}
}

func TestRunPairs(t *testing.T) {
	code, out, _ := execCLI(t, "-pairs", "12", "18", "24")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	want := "12 18 -> gcd 6 lcm 36\n24 24 -> gcd 24 lcm 24\n"
	if out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}

func TestRunJSON(t *testing.T) {
	code, out, stderr := execCLI(t, "-json", "4", "6")
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (stderr %q)", code, stderr)
	}
	var got struct {
		Operands []int64 `json:"operands"`
		GCD      int64   `json:"gcd"`
		LCM      int64   `json:"lcm"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("decode %q: %v", out, err)
	}
	if got.GCD != 2 || got.LCM != 12 {
		t.Fatalf("gcd/lcm = %d/%d, want 2/12", got.GCD, got.LCM)
	}
	if len(got.Operands) != 2 || got.Operands[0] != 4 || got.Operands[1] != 6 {
		t.Fatalf("operands = %v, want [4 6]", got.Operands)
	}
}

func TestRunRejectsNonInteger(t *testing.T) {
	code, _, stderr := execCLI(t, "12", "eighteen")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(stderr, "not a base-10 integer") {
		t.Fatalf("stderr %q does not explain the bad operand", stderr)
	}
}

func TestRunRequiresOperands(t *testing.T) {
	code, _, _ := execCLI(t)
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}
