package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runRepl runs the repl with the given input, and returns everything it printed.
func runRepl(t *testing.T, input string) string {
	t.Helper()
	dir := t.TempDir()

	inPath := filepath.Join(dir, "in")
	if err := os.WriteFile(inPath, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(inPath)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()

	outPath := filepath.Join(dir, "out")
	out, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()

	stdin, stdout := os.Stdin, os.Stdout
	defer func() { os.Stdin, os.Stdout = stdin, stdout }()
	os.Stdin, os.Stdout = in, out
	repl()

	printed, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	return string(printed)
}

// TestRepl checks the output of the repl for valid and invalid input.
func TestRepl(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"zigzag reads string then int", "6\nPAYPALISHIRING 3\n", "\nPAHNAPLSIIGYIR\n"},
		{"zigzag text can contain spaces", "6\nHELLO BIG WORLD 3\n", "\nHOGREL I OLLBWD\n"},
		{"zigzag with a single word", "6\nabc\n", "expected input: string (white) int"},
		{"regex", "10\naab c*a*b\n", "\ntrue\n"},
		{"regex with a single word", "10\naa\n", "expected input: string (white) string"},
		{"invalid integer", "9\nabc\n", "invalid syntax"},
		{"integer out of range", "7\n99999999999999999999\n", "value out of range"},
		{"empty line keeps the problem", "22\n\n", "(22)> (22)> "},
		{"unknown problem returns to the selection", "999\n", "not in solution set\n(_)> "},
		{"q returns to the selection", "22\nq\n", "(22)> \n(_)> "},
		{"coin change limit", "322\n10000001\n", "the amount can be at most 10000000."},
		{"pre-generated dungeon", "174\n1\n", "\n3\n"},
		{"dungeon of size 0", "174\n2\n0 3\n", "at least 1 row and 1 column"},
		{"dungeon of negative size", "174\n2\n-1 3\n", "at least 1 row and 1 column"},
		{"dungeon size with leftover input", "174\n2\n2 2 q\n", "expected input: int (white) int\n\n(174)> "},
		{"entered dungeon", "174\n3\n-2 -3 3, -5 -10 1, 10 30 -5\n", "\n7\n"},
		{"entered dungeon with wide values", "174\n3\n-1000 5\n", "+-------+-------+\n|       |       |\n|-1000  |    5  |\n"},
		{"entered dungeon with uneven rows", "174\n3\n1 2, 3\n", "row 2 has 1 rooms, but the first row has 2."},
		{"entered dungeon with an empty row", "174\n3\n1 2,\n", "row 2 of the dungeon is empty."},
		{"entered dungeon with text", "174\n3\n1 x\n", "invalid syntax"},
		{"count and say", "38\n4\n", "\n1211\n"},
		{"count and say with a starting value", "38\n3 22\n", "\n22\n\n(38)> "},
		{"count and say with another starting value", "38\n3 5\n", "\n1115\n"},
		{"count and say with too much input", "38\n3 5 5\n", "expected input: int (white) string"},
		{"line longer than 64 KB", "3\n" + strings.Repeat("ab", 35000) + "\n", "\n2\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runRepl(t, tt.input); !strings.Contains(got, tt.want) {
				t.Errorf("output does not contain %q:\n%s", tt.want, got)
			}
		})
	}
}

// TestQuit checks that nothing after a quit command is processed.
func TestQuit(t *testing.T) {
	// anything after quitting should not be processed
	for _, input := range []string{"q\n22\n", "exit\n22\n", "qq\n22\n", "9\nqq\n22\n"} {
		if got := runRepl(t, input); strings.Contains(got, "(22)> ") {
			t.Errorf("repl kept running after input %q:\n%s", input, got)
		}
	}
}

// TestListedProblemsExist checks that every problem in the help list can be selected.
func TestListedProblemsExist(t *testing.T) {
	list := runRepl(t, "help\n")
	count := 0
	for _, line := range strings.Split(list, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || strings.HasPrefix(line, "(") {
			continue
		}
		count++
		if got := runRepl(t, fields[0]+"\n"); !strings.Contains(got, "("+fields[0]+")> ") {
			t.Errorf("problem %s is listed but can not be selected:\n%s", fields[0], got)
		}
	}
	if count == 0 {
		t.Error("no problems were listed")
	}
}
