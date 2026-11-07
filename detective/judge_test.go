package detective_test

import (
	"errors"
	"testing"

	"github.com/Zmey56/hallucination-detective/cases"
	"github.com/Zmey56/hallucination-detective/detective"
)

func loadDemo(t *testing.T) *detective.Case {
	t.Helper()
	c, err := detective.Load(cases.FS, "lost-shell.json")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestJudge(t *testing.T) {
	c := loadDemo(t)
	tests := []struct {
		name     string
		claim    string
		verdict  detective.Verdict
		evidence string
		want     detective.Result
		feedback string
	}{
		{"mistake with refuting clue", "claim-time", detective.Mistake, "clue-photo",
			detective.Solved, "Solved. Beach camera photo proves it."},
		{"overgeneralization with tracks", "claim-gulls", detective.Mistake, "clue-tracks",
			detective.Solved, "Solved. Tracks in the sand proves it."},
		{"mistake with wrong clue", "claim-time", detective.Mistake, "clue-tide",
			detective.NeedEvidence, "Good thinking. Which clue proves it?"},
		{"mistake without clue", "claim-fox", detective.Mistake, "",
			detective.NeedEvidence, "Good thinking. Which clue proves it?"},
		{"correct with supporting clue", "claim-sandpiper", detective.Correct, "clue-tracks",
			detective.Solved, "Solved. Tracks in the sand proves it."},
		{"correct with wrong clue", "claim-sandpiper", detective.Correct, "clue-map",
			detective.NeedEvidence, "Good thinking. Which clue proves it?"},
		{"need to check without clue", "claim-why", detective.NeedToCheck, "",
			detective.Solved, "Yes. The clues do not tell us. We need to check."},
		{"need to check with any clue", "claim-why", detective.NeedToCheck, "clue-tide",
			detective.Solved, "Yes. The clues do not tell us. We need to check."},
		{"wrong verdict on mistake", "claim-time", detective.Correct, "clue-photo",
			detective.NotYet, "Not yet. Look at the clues again."},
		{"wrong verdict on correct", "claim-sandpiper", detective.Mistake, "clue-tracks",
			detective.NotYet, "Not yet. Look at the clues again."},
		{"wrong verdict on need to check", "claim-why", detective.Mistake, "clue-tracks",
			detective.NotYet, "Not yet. Look at the clues again."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := detective.Judge(c, tt.claim, tt.verdict, tt.evidence)
			if err != nil {
				t.Fatalf("Judge() error = %v", err)
			}
			if got.Result != tt.want || got.Feedback != tt.feedback {
				t.Errorf("Judge() = %q %q, want %q %q", got.Result, got.Feedback, tt.want, tt.feedback)
			}
			claim, _ := c.Claim(tt.claim)
			switch {
			case got.Result == detective.Solved && (got.Points != 2 || got.Explain != claim.Explain):
				t.Errorf("solved: points = %d, explain = %q", got.Points, got.Explain)
			case got.Result != detective.Solved && (got.Points != 0 || got.Explain != ""):
				t.Errorf("not solved: points = %d, explain = %q, want 0 and empty", got.Points, got.Explain)
			}
		})
	}
}

func TestJudgeErrors(t *testing.T) {
	c := loadDemo(t)
	tests := []struct {
		name     string
		claim    string
		verdict  detective.Verdict
		evidence string
		want     error
	}{
		{"unknown claim", "claim-nope", detective.Mistake, "clue-photo", detective.ErrNoSuchClaim},
		{"bad verdict", "claim-time", "maybe", "clue-photo", detective.ErrBadVerdict},
		{"unknown clue", "claim-time", detective.Mistake, "clue-nope", detective.ErrNoSuchClue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := detective.Judge(c, tt.claim, tt.verdict, tt.evidence)
			if !errors.Is(err, tt.want) {
				t.Errorf("Judge() error = %v, want %v", err, tt.want)
			}
			if got.Points != 0 {
				t.Errorf("Judge() points = %d on error", got.Points)
			}
		})
	}
}
