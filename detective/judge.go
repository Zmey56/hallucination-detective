package detective

import (
	"errors"
	"slices"
)

// Result is how a verdict turned out.
type Result string

const (
	Solved       Result = "solved"        // right verdict + valid evidence
	NeedEvidence Result = "need_evidence" // right verdict, but the clue does not prove it
	NotYet       Result = "not_yet"       // wrong verdict, try again (no penalty)
)

// Points for a solved claim. Nothing else gives or takes points.
const solvedPoints = 2

var (
	ErrNoSuchClaim = errors.New("no such claim")
	ErrBadVerdict  = errors.New("verdict must be correct, mistake or need_to_check")
	ErrNoSuchClue  = errors.New("no such clue")
)

// Outcome is what the player sees after a verdict.
type Outcome struct {
	Result   Result
	Points   int    // 2 when Solved, otherwise 0. Never negative.
	Feedback string // short, child-friendly, no emotions from SWARM
	Explain  string // filled ONLY when Solved
}

// Judge checks the player's verdict on one claim and the clue they chose
// as evidence. A right verdict alone is not enough: the clue must prove it.
func Judge(c *Case, claimID string, v Verdict, evidenceClueID string) (Outcome, error) {
	claim, ok := c.Claim(claimID)
	if !ok {
		return Outcome{}, ErrNoSuchClaim
	}
	if !v.Valid() {
		return Outcome{}, ErrBadVerdict
	}
	var evidence *Clue
	if evidenceClueID != "" {
		if evidence, ok = c.Clue(evidenceClueID); !ok {
			return Outcome{}, ErrNoSuchClue
		}
	}

	if v != claim.Verdict {
		return Outcome{Result: NotYet, Feedback: "Not yet. Look at the clues again."}, nil
	}

	var proof []string
	switch claim.Verdict {
	case NeedToCheck:
		return solved(claim, "Yes. The clues do not tell us. We need to check."), nil
	case Mistake:
		proof = claim.RefutedBy
	case Correct:
		proof = claim.SupportedBy
	}
	if evidence == nil || !slices.Contains(proof, evidence.ID) {
		return Outcome{Result: NeedEvidence, Feedback: "Good thinking. Which clue proves it?"}, nil
	}
	return solved(claim, "Solved. "+evidence.Title+" proves it."), nil
}

func solved(claim *Claim, feedback string) Outcome {
	return Outcome{Result: Solved, Points: solvedPoints, Feedback: feedback, Explain: claim.Explain}
}
