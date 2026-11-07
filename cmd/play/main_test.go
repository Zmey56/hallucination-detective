package main

import (
	"strings"
	"testing"
)

func TestPlayThrough(t *testing.T) {
	input := strings.Join([]string{
		"h",      // hint for claim-time
		"1", "1", // wrong try: "correct" with clue 1 -> not yet
		"2", "1", // mistake, beach camera photo -> solved
		"2", "2", // claim-fox: mistake, beach map
		"x",      // invalid input
		"1", "3", // claim-sandpiper: correct, tracks
		"2", "4", // claim-gulls: mistake, bird card
		"3", // claim-why: need to check
	}, "\n") + "\n"

	var out strings.Builder
	if err := run(strings.NewReader(input), &out, "lost-shell.json"); err != nil {
		t.Fatalf("run() = %v", err)
	}
	got := out.String()
	for _, want := range []string{
		"The Lost Shell",
		`SWARM says: "The shell was gone before 7:00."   [confidence: 100%]`,
		"Hint: Look for a clue with a time on it.",
		"Not yet. Look at the clues again.",
		"Solved. Beach camera photo proves it.",
		"Please type 1, 2, 3, h or c.",
		"Yes. The clues do not tell us. We need to check.",
		"Case closed. Score: 10 of 10.",
		"Remember: a confident answer is not the same as a correct one.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output is missing %q\n--- output ---\n%s", want, got)
		}
	}
}

func TestEOFStopsCleanly(t *testing.T) {
	var out strings.Builder
	if err := run(strings.NewReader("2\n"), &out, "lost-shell.json"); err != nil {
		t.Fatalf("run() = %v, want nil on EOF", err)
	}
	if strings.Contains(out.String(), "Case closed") {
		t.Error("game finished, but input ended early")
	}
}
