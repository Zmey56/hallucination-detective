package detective_test

import (
	"strings"
	"testing"

	"github.com/Zmey56/hallucination-detective/cases"
	"github.com/Zmey56/hallucination-detective/detective"
)

// These tests check learning design rules, not code. They run over every
// embedded case, so a new case is checked as soon as it is added.

func allCases(t *testing.T) []*detective.Case {
	t.Helper()
	all, err := detective.LoadAll(cases.FS)
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func count(c *detective.Case, v detective.Verdict) int {
	n := 0
	for _, cm := range c.Claims {
		if cm.Verdict == v {
			n++
		}
	}
	return n
}

// A child must be able to prove the AI wrong with evidence, not only feel it.
func TestEveryMistakeCanBeRefuted(t *testing.T) {
	for _, c := range allCases(t) {
		t.Run(c.ID, func(t *testing.T) {
			for _, cm := range c.Claims {
				if cm.Verdict == detective.Mistake && len(cm.RefutedBy) == 0 {
					t.Errorf("claim %q is a mistake, but no clue refutes it", cm.ID)
				}
			}
		})
	}
}

// When the AI is right, a clue must show it. Agreeing also needs evidence.
func TestEveryCorrectClaimIsSupported(t *testing.T) {
	for _, c := range allCases(t) {
		t.Run(c.ID, func(t *testing.T) {
			for _, cm := range c.Claims {
				if cm.Verdict == detective.Correct && len(cm.SupportedBy) == 0 {
					t.Errorf("claim %q is correct, but no clue supports it", cm.ID)
				}
			}
		})
	}
}

// If the AI is always wrong, kids learn to reject everything,
// which is a different mistake.
func TestAIIsSometimesRight(t *testing.T) {
	for _, c := range allCases(t) {
		t.Run(c.ID, func(t *testing.T) {
			if count(c, detective.Correct) == 0 {
				t.Error("case has no correct claim")
			}
		})
	}
}

// "We need to check" is a valid detective answer.
func TestSomeThingsCannotBeDecided(t *testing.T) {
	for _, c := range allCases(t) {
		t.Run(c.ID, func(t *testing.T) {
			if count(c, detective.NeedToCheck) == 0 {
				t.Error("case has no need_to_check claim")
			}
		})
	}
}

// Sounding sure is not the same as being right. The most confident claim
// is wrong, and a right claim sounds less sure than a wrong one.
func TestConfidenceIsNotCorrectness(t *testing.T) {
	for _, c := range allCases(t) {
		t.Run(c.ID, func(t *testing.T) {
			top := c.Claims[0]
			maxMistake, minCorrect := -1, 101
			for _, cm := range c.Claims {
				if cm.Confidence > top.Confidence {
					top = cm
				}
				switch cm.Verdict {
				case detective.Mistake:
					maxMistake = max(maxMistake, cm.Confidence)
				case detective.Correct:
					minCorrect = min(minCorrect, cm.Confidence)
				}
			}
			if top.Verdict != detective.Mistake {
				t.Errorf("most confident claim %q is %q, want a mistake", top.ID, top.Verdict)
			}
			if minCorrect >= maxMistake {
				t.Error("no correct claim has lower confidence than a mistake")
			}
		})
	}
}

// Support is removed step by step (scaffolding). Later claims get
// fewer hints, so the child learns to check without help.
func TestHintsFade(t *testing.T) {
	for _, c := range allCases(t) {
		t.Run(c.ID, func(t *testing.T) {
			for i := 1; i < len(c.Claims); i++ {
				prev, cur := c.Claims[i-1], c.Claims[i]
				if len(cur.Hints) > len(prev.Hints) {
					t.Errorf("claim %q has %d hints, more than %q with %d",
						cur.ID, len(cur.Hints), prev.ID, len(prev.Hints))
				}
			}
			if last := c.Claims[len(c.Claims)-1]; len(last.Hints) > 1 {
				t.Errorf("last claim %q has %d hints, want at most 1", last.ID, len(last.Hints))
			}
		})
	}
}

// SWARM is a tool, not a friend. It reports claims; it has no feelings
// and does not try to keep the child playing.
func TestSwarmNeverSoundsHuman(t *testing.T) {
	banned := []string{
		"i feel", "i'm sad", "i am sad", "i'm happy", "i am happy", "i love",
		"sorry", "my friend", "best friend", "miss you", "come back", "don't leave",
	}
	for _, c := range allCases(t) {
		t.Run(c.ID, func(t *testing.T) {
			fields := map[string]string{"intro": c.Intro}
			for _, cm := range c.Claims {
				fields[cm.ID+".ai_says"] = cm.AISays
				fields[cm.ID+".explain"] = cm.Explain
			}
			for field, text := range fields {
				lower := strings.ToLower(text)
				for _, phrase := range banned {
					if strings.Contains(lower, phrase) {
						t.Errorf("%s contains %q", field, phrase)
					}
				}
			}
		})
	}
}

// Each kind of AI mistake needs at least one example to learn from.
func TestEveryErrorKindIsTaught(t *testing.T) {
	seen := map[detective.ErrorKind]bool{}
	for _, c := range allCases(t) {
		for _, cm := range c.Claims {
			seen[cm.ErrorKind] = true
		}
	}
	for _, k := range []detective.ErrorKind{detective.Fabrication, detective.ConfidentWrong, detective.Overgeneralization} {
		if !seen[k] {
			t.Errorf("no case teaches error kind %q", k)
		}
	}
}
