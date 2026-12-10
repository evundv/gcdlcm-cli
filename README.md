# gcdlcm-cli

A small command-line tool that folds a list of integers into one greatest
common divisor and one least common multiple. It uses only the Go standard
library: the GCD follows the Euclidean algorithm and the LCM is computed as
`a / gcd(a, b) * b`, which keeps the intermediate product inside int64 for
as long as the final result fits.

## Quick start

```
git clone https://github.com/evundv/gcdlcm-cli
cd gcdlcm-cli
go build -o gcdlcm .
./gcdlcm 12 18 24
```

```
operands: 12 18 24
gcd: 6
lcm: 72
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `-json` | `false` | encode the report as indented JSON |
| `-pairs` | `false` | combine consecutive operands two at a time |
| `-sep` | `" "` | separator used between operands in text output |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | a report was printed |
| `1` | an operand is not a base-10 integer, or an int64 overflow |
| `2` | usage error: unknown flag or no operands |

## Sample runs

In pairwise mode each line covers two operands, and a trailing operand is
paired with itself:

```
$ ./gcdlcm -pairs 12 18 24
12 18 -> gcd 6 lcm 36
24 24 -> gcd 24 lcm 24
```

The JSON form carries the same numbers with explicit keys:

```
$ ./gcdlcm -json 4 6
{
  "operands": [
    4,
    6
  ],
  "gcd": 2,
  "lcm": 12
}
```

## Implementation notes

- Operands are normalised to their absolute value before folding.
- A zero operand makes the least common multiple zero; `gcd(0, 0)` is 0.
- Overflow is detected before the multiplication, never after it.

## Tests

```
go test ./...
```
