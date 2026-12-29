package opt

import (
	"strings"
	"testing"
)

type streamArgs struct {
	Out     string   `opt:"o" alt:"output"`
	Verbose bool     `opt:"v" alt:"verbose"`
	Num     int      `opt:"n" alt:"num" def:"3"`
	Tags    []string `opt:"t" alt:"tag" sep:","`
	Codes   [2]int   `opt:"codes" sep:","`
	Level   *int     `opt:"level"`
	Pos     []string `opt:"[]"`
}

// A lone "-" names the standard input or output and is a value like any
// other.
func TestDashIsAValue(t *testing.T) {
	for _, args := range [][]string{
		{"app", "-o", "-", "x"},
		{"app", "--output", "-", "x"},
		{"app", "-vo", "-", "x"},
		{"app", "--output=-", "x"},
		{"app", "-o=-", "x"},
	} {
		var a streamArgs
		if err := UnmarshalArgs(&a, args); err != nil {
			t.Errorf("%q: %v", args, err)
			continue
		}
		if a.Out != "-" || len(a.Pos) != 1 || a.Pos[0] != "x" {
			t.Errorf("%q: Out = %q, Pos = %q", args, a.Out, a.Pos)
		}
	}

	// A boolean switch still takes nothing, and "-" stays positional.
	var a streamArgs
	if err := UnmarshalArgs(&a, []string{"app", "-v", "-", "x"}); err != nil {
		t.Fatal(err)
	}
	if !a.Verbose || len(a.Pos) != 2 || a.Pos[0] != "-" {
		t.Errorf("Verbose = %v, Pos = %q", a.Verbose, a.Pos)
	}

	// A token that looks like a flag is still not a value.
	for _, args := range [][]string{{"app", "-o", "-x"}, {"app", "--output", "--num"}, {"app", "-o", "--"}} {
		var a streamArgs
		if err := UnmarshalArgs(&a, args); err == nil {
			t.Errorf("%q: no error", args)
		}
	}
}

// One bad value is one error, whatever fields come after it.
func TestErrorIsReportedOnce(t *testing.T) {
	for _, args := range [][]string{
		{"app", "--num", "0x10"},
		{"app", "--num", "bad", "-o", "file"},
		{"app", "--num", "bad", "--tag", "a"},
	} {
		var a streamArgs
		err := UnmarshalArgs(&a, args)
		if err == nil {
			t.Fatalf("%q: no error", args)
		}
		if lines := strings.Split(err.Error(), "\n"); len(lines) != 1 {
			t.Errorf("%q: %d errors: %q", args, len(lines), lines)
		}
	}

	// Two bad values are two errors.
	var a streamArgs
	err := UnmarshalArgs(&a, []string{"app", "--num", "bad", "--codes", "x,y"})
	if err == nil || len(strings.Split(err.Error(), "\n")) != 2 {
		t.Errorf("two bad values: %v", err)
	}
}
