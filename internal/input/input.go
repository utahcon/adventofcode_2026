// Package input picks and reads a day's puzzle input.
//
// Importing it registers a -real flag. Without the flag, the sample input
// (test.input) is used; with it, the full puzzle input (real.input) is used.
// Both files are read from the current directory, so run each day from its
// own folder: cd dayN && go run . [-real]
package input

import (
	"flag"
	"os"
)

const (
	TestFile = "test.input"
	RealFile = "real.input"
)

var useReal = flag.Bool("real", false, "use "+RealFile+" instead of "+TestFile)

// Filename returns the input file chosen by the -real flag.
//
// It calls flag.Parse if main has not already done so. A day that defines
// its own flags must define them before calling Filename or Read.
func Filename() string {
	if !flag.Parsed() {
		flag.Parse()
	}
	if *useReal {
		return RealFile
	}
	return TestFile
}

// Read returns the contents of the input file chosen by the -real flag.
func Read() ([]byte, error) {
	return os.ReadFile(Filename())
}
