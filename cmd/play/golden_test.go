package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files in testdata")

// TestGoldenFullGame compares the full output of a scripted game with
// testdata/full_game.golden. Run "go test ./cmd/play -update" after an
// intended change to the game text.
func TestGoldenFullGame(t *testing.T) {
	input := strings.Join([]string{
		"1", "1", // claim-time: wrong try
		"h",      // one hint
		"2", "1", // claim-time: mistake, beach camera photo
		"2", "2", // claim-fox: mistake, beach map
		"1", "3", // claim-sandpiper: correct, tracks
		"2", "3", // claim-gulls: mistake, tracks
		"3", // claim-why: need to check
	}, "\n") + "\n"

	var out strings.Builder
	if err := run(strings.NewReader(input), &out, "lost-shell.json"); err != nil {
		t.Fatalf("run() = %v", err)
	}
	got := out.String()

	golden := filepath.Join("testdata", "full_game.golden")
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if got == string(want) {
		return
	}
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	for i := range max(len(gotLines), len(wantLines)) {
		var g, w string
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if g != w {
			t.Fatalf("output differs from %s at line %d:\n got: %q\nwant: %q\n(run with -update if the change is intended)",
				golden, i+1, g, w)
		}
	}
}
