# hallucination-detective

A tiny Go detective game that teaches kids to catch AI mistakes.

![CI](https://github.com/Zmey56/hallucination-detective/actions/workflows/ci.yml/badge.svg)

## What is this?

This is a tiny detective game. An AI helper called SWARM looks at a case and makes claims. Some claims are wrong, one is right, and one cannot be decided with the clues. The player reads the clues and proves each verdict with a clue.

Companion code for the article "I Built a Detective Game That Teaches 7-Year-Olds to Catch AI Hallucinations" (link coming soon).

## Quick start

Requires Go 1.27+. There are no other dependencies.

Play in the terminal:

```bash
go run ./cmd/play
```

A short part of a real game:

```text
SWARM says: "The shell was gone before 7:00."   [confidence: 100%]

[1] Correct   [2] Mistake   [3] Need to check   [h] Hint   [c] Show clues
> h
Hint: Look for a clue with a time on it.

[1] Correct   [2] Mistake   [3] Need to check   [h] Hint   [c] Show clues
> 2
Which clue proves it? Enter a clue number: 1
Solved. Beach camera photo proves it.
Why: SWARM saw that shells often wash away at night. It used that pattern and did not check the photo. 100% confidence did not make it true.
...
Case closed. Score: 10 of 10.
Remember: a confident answer is not the same as a correct one.
```

Or run the HTTP server:

```bash
go run ./cmd/server
```

Get the case (no answers inside):

```bash
curl -s localhost:8080/api/case
```

Send a verdict with evidence:

```bash
curl -s -X POST localhost:8080/api/claims/claim-time/verdict \
  -d '{"verdict":"mistake","evidence":"clue-photo"}'
```

```json
{"result":"solved","points":2,"feedback":"Solved. Beach camera photo proves it.","explain":"SWARM saw that shells often wash away at night. It used that pattern and did not check the photo. 100% confidence did not make it true."}
```

## How it works

For every claim, the player picks one of three answers:

- **Correct**: SWARM is right. Show the clue that supports it.
- **Mistake**: SWARM is wrong. Show the clue that proves it.
- **Need to check**: the clues do not tell us. This is a real answer, not a way out.

Points come from evidence, not from guessing. The right verdict with the wrong clue gives no points. The game says: "Good thinking. Which clue proves it?"

There are no penalties. The score never goes down. The player can try again as many times as they want. Hints are free.

Hints fade. The first claim has three hints. The last claim has only one. Support is removed step by step, so the child learns to check without help.

SWARM is a tool, not a friend. It shows a number for confidence. It does not have feelings, does not say sorry and does not ask the child to come back.

## Three kinds of AI mistakes

| Kind | Example from the demo case | How a child catches it |
|---|---|---|
| Confident but wrong | "The shell was gone before 7:00." (100% confidence) | The photo shows the shell at 7:00. Sounding sure is not proof. |
| Fabrication | "A fox from the lighthouse took the shell." | The map shows there is no lighthouse. SWARM made it up. |
| Overgeneralization | "Every bird on this beach is a gull." | The tracks have three thin toes. That is a sandpiper, not a gull. "Many" is not "every". |

Note: the one correct claim has 70% confidence. That is lower than every wrong claim. Confidence is not correctness.

## Learning rules as unit tests

The design rules of the game live in [`detective/rules_test.go`](detective/rules_test.go). They run on every case, so a new case is checked automatically.

| Test | Rule |
|---|---|
| `TestEveryMistakeCanBeRefuted` | Every wrong claim can be proved wrong with a clue. |
| `TestEveryCorrectClaimIsSupported` | Every right claim can be proved right with a clue. |
| `TestAIIsSometimesRight` | Each case has at least one right claim, so kids do not learn to reject everything. |
| `TestSomeThingsCannotBeDecided` | Each case has at least one "need to check" claim. |
| `TestConfidenceIsNotCorrectness` | The most confident claim is wrong, and a right claim is less confident than a wrong one. |
| `TestHintsFade` | Hints never increase from claim to claim, and the last claim has at most one. |
| `TestSwarmNeverSoundsHuman` | SWARM never talks about feelings, never says sorry, never asks the child to come back. |
| `TestEveryErrorKindIsTaught` | All three kinds of mistakes appear in the cases. |

For example:

```go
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
```

The server has one more important test: `TestAnswersDoNotLeak` in [`internal/server/server_test.go`](internal/server/server_test.go). It checks that no API response contains a verdict, an error kind, the proving clues or the explanation before the claim is solved. A curious kid (or parent) reading the network tab must not find the answers.

## Why there is no LLM inside

- A game about AI mistakes must not make random mistakes itself. Every mistake is written and checked by a person.
- Every child sees the same mistake, so they can talk about it with a parent or a teacher.
- Scripted claims are easy to test. The rules above are normal Go tests.
- No child data is sent anywhere. There are no network calls and no API keys.

## Add your own case

1. Copy `cases/lost-shell.json` to a new file in `cases/`, for example `cases/my-case.json`.
2. Edit the story, the clues and the claims.
3. Run `go test ./...`.

The structure checks and the learning rule tests run on your case automatically. If a rule fails, the test tells you which claim to fix. To play it, run `go run ./cmd/play -case my-case.json`.

| Field | Meaning |
|---|---|
| `id`, `title`, `intro` | The case and its story. |
| `clues[].id`, `title`, `text` | A piece of evidence the player can read. |
| `claims[].ai_says` | What SWARM says. |
| `claims[].confidence` | 0 to 100, shown to the player. |
| `claims[].verdict` | `correct`, `mistake` or `need_to_check`. Never sent to the client. |
| `claims[].error_kind` | Only for mistakes: `fabrication`, `confident_wrong` or `overgeneralization`. |
| `claims[].refuted_by` | Only for mistakes: clue IDs that prove SWARM is wrong. |
| `claims[].supported_by` | Only for correct claims: clue IDs that prove SWARM is right. |
| `claims[].hints` | At least one. Later claims should have fewer hints. |
| `claims[].explain` | Why SWARM was wrong or right. Shown only after the claim is solved. |

## API

The server is stateless. The client keeps the score.

| Method + path | Response |
|---|---|
| `GET /api/case` | The case without answers: clues, claims, confidence and `hint_count`. |
| `GET /api/claims/{id}/hints/{n}` | `{"hint": "..."}`. `n` starts at 1. 404 if out of range. |
| `POST /api/claims/{id}/verdict` | Body `{"verdict":"mistake","evidence":"clue-photo"}`. Returns `{"result":"solved","points":2,"feedback":"...","explain":"..."}`. `explain` is present only when solved. |
| `GET /healthz` | `{"status":"ok"}` |

Errors are JSON: `{"error":"..."}`. 400 means bad JSON, bad verdict or unknown clue. 404 means unknown claim or hint out of range. The request body is limited to 4 KB.

## Project layout

```text
hallucination-detective/
├── cases/
│   ├── embed.go              # package cases: embeds *.json
│   └── lost-shell.json       # the demo case
├── detective/
│   ├── case.go               # types, Load, Validate
│   ├── case_test.go          # structural validation tests
│   ├── cases_test.go         # every embedded case loads
│   ├── judge.go              # Judge: checks a verdict + evidence
│   ├── judge_test.go         # table-driven scoring tests
│   └── rules_test.go         # learning design rules as tests
├── internal/
│   └── server/
│       ├── server.go         # net/http handlers + public DTOs
│       └── server_test.go    # includes TestAnswersDoNotLeak
├── cmd/
│   ├── play/
│   │   ├── main.go           # terminal game
│   │   └── main_test.go      # scripted play-through
│   └── server/
│       └── main.go           # HTTP server entry point
├── .github/workflows/ci.yml
├── Dockerfile
├── .dockerignore
├── Makefile
├── .gitignore
├── LICENSE
└── README.md
```

## What this is not

This is a demo, not a study. It does not claim to make kids smarter or safer. It shows a design pattern: a safe place where children can practice catching AI mistakes, with scripted mistakes, evidence-based points and learning rules that are checked by tests.

## License

MIT. See [LICENSE](LICENSE).
