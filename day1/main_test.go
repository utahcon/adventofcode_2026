package main

import (
	"bytes"
	"maps"
	"math"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

// TestCountNumbers is a "table-driven" test: each row is one case, and the
// loop below runs them all. Adding a case is a one-line change.
func TestCountNumbers(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    map[int64]int
		wantErr string // a substring the error should contain; "" means no error
	}{
		{name: "empty", input: "", want: map[int64]int{}},
		{name: "only whitespace", input: " \n\t\r\n", want: map[int64]int{}},
		{name: "basic", input: "1\n2\n2\n", want: map[int64]int{1: 1, 2: 2}},
		{name: "no trailing newline", input: "5\n5", want: map[int64]int{5: 2}},
		{name: "CRLF line endings", input: "7\r\n7\r\n", want: map[int64]int{7: 2}},
		{name: "blank lines and spaces", input: "\n\n  3  \n\n3\n", want: map[int64]int{3: 2}},
		{name: "several per line", input: "1 2\t3", want: map[int64]int{1: 1, 2: 1, 3: 1}},
		{name: "signs", input: "-4 +4 4 -0", want: map[int64]int{-4: 1, 4: 2, 0: 1}},
		{name: "leading zeros", input: "007", want: map[int64]int{7: 1}},
		{name: "max int64", input: "9223372036854775807", want: map[int64]int{math.MaxInt64: 1}},
		{name: "min int64", input: "-9223372036854775808", want: map[int64]int{math.MinInt64: 1}},

		{name: "too big", input: "9223372036854775808", wantErr: "line 1: number does not fit"},
		{name: "too small", input: "-9223372036854775809", wantErr: "line 1: number does not fit"},
		{name: "letter", input: "1\n2\nabc\n", wantErr: "line 3: unexpected character 'a'"},
		{name: "sign in middle", input: "12-3", wantErr: "unexpected character '-'"},
		{name: "lone sign", input: "1\n-\n", wantErr: "line 2: '+' or '-' with no digits"},
		{name: "lone sign at EOF", input: "+", wantErr: "'+' or '-' with no digits"},
		{name: "decimal", input: "1.5", wantErr: "unexpected character '.'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Run every case twice: once normally, and once with a reader
			// that returns one byte per Read. The second run checks that
			// numbers split across buffer boundaries are handled correctly.
			for _, mode := range []string{"whole", "one byte at a time"} {
				var got map[int64]int
				var err error
				if mode == "whole" {
					got, err = countNumbers(strings.NewReader(tt.input))
				} else {
					got, err = countNumbers(iotest.OneByteReader(strings.NewReader(tt.input)))
				}

				if tt.wantErr != "" {
					if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
						t.Fatalf("%s: got error %v, want one containing %q", mode, err, tt.wantErr)
					}
					continue
				}
				if err != nil {
					t.Fatalf("%s: unexpected error: %v", mode, err)
				}
				if !maps.Equal(got, tt.want) {
					t.Fatalf("%s: got %v, want %v", mode, got, tt.want)
				}
			}
		})
	}
}

// TestCountNumbersReadError checks that an I/O error is returned rather than
// treated as the end of the file.
func TestCountNumbersReadError(t *testing.T) {
	r := iotest.TimeoutReader(strings.NewReader("1 2 3")) // fails on the 2nd Read
	if _, err := countNumbers(r); err == nil {
		t.Fatal("expected an error from the failing reader, got nil")
	}
}

func TestRankTieBreak(t *testing.T) {
	// 5 and 9 both appear twice; the smaller one must come first.
	got := rank(map[int64]int{9: 2, 5: 2, 1: 3, 7: 1})
	want := []int64{1, 5, 9, 7}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestProductNoOverflow(t *testing.T) {
	// MaxInt64 squared is far beyond int64; math/big must get it exactly.
	got := product([]int64{math.MaxInt64, math.MaxInt64}).String()
	want := "85070591730234615847396907784232501249"
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// TestRun checks the full program against the known answers.
func TestRun(t *testing.T) {
	var out bytes.Buffer
	if err := run("test.input", 3, &out); err != nil {
		t.Fatal(err)
	}
	want := "Part One: 186276\nPart Two: 193050\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestRunBadCount(t *testing.T) {
	for _, count := range []int{0, -1, 1000} {
		if err := run("test.input", count, &bytes.Buffer{}); err == nil {
			t.Errorf("count %d: expected an error, got nil", count)
		}
	}
}

// BenchmarkCountNumbers measures parsing speed on about 10 MB of input.
// Run it with: go test -bench . -benchmem
func BenchmarkCountNumbers(b *testing.B) {
	var sb strings.Builder
	for i := range 1_000_000 {
		sb.WriteString(strconv.Itoa(i % 1000 * 37))
		sb.WriteByte('\n')
	}
	input := sb.String()

	b.SetBytes(int64(len(input))) // makes the benchmark report MB/s
	for b.Loop() {
		if _, err := countNumbers(strings.NewReader(input)); err != nil {
			b.Fatal(err)
		}
	}
}
