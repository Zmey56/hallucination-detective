package detective_test

import (
	"fmt"
	"log"

	"github.com/Zmey56/hallucination-detective/cases"
	"github.com/Zmey56/hallucination-detective/detective"
)

// The right verdict is not enough: points come only with a clue that proves it.
func ExampleJudge() {
	c, err := detective.Load(cases.FS, "lost-shell.json")
	if err != nil {
		log.Fatal(err)
	}

	tries := []struct {
		verdict  detective.Verdict
		evidence string
	}{
		{detective.Correct, "clue-photo"}, // wrong verdict
		{detective.Mistake, "clue-tide"},  // right verdict, wrong clue
		{detective.Mistake, "clue-photo"}, // right verdict, proving clue
	}
	for _, try := range tries {
		out, err := detective.Judge(c, "claim-time", try.verdict, try.evidence)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s, %d points: %s\n", out.Result, out.Points, out.Feedback)
	}
	// Output:
	// not_yet, 0 points: Not yet. Look at the clues again.
	// need_evidence, 0 points: Good thinking. Which clue proves it?
	// solved, 2 points: Solved. Beach camera photo proves it.
}

func ExampleCase_MaxScore() {
	c, err := detective.Load(cases.FS, "lost-shell.json")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d claims, max score %d\n", len(c.Claims), c.MaxScore())
	// Output:
	// 5 claims, max score 10
}
