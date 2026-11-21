# hallucination-detective

A tiny Go detective game that teaches kids to catch AI mistakes.

![CI](https://github.com/Zmey56/hallucination-detective/actions/workflows/ci.yml/badge.svg)

## What is this?

This is a small detective game for children aged 7 to 9. A child plays it together with an adult. An AI helper called SWARM looks at a case and makes claims. Some claims are wrong, one is right, and one cannot be decided with the clues. The child reads the clues and proves each answer with a clue.

The game is for children and the adults who play with them: parents and teachers. It is also for developers who want to see how the learning rules are checked with code.

Companion code for the article "I Built a Detective Game That Teaches 7-Year-Olds to Catch AI Hallucinations" (link coming soon).

## What is an AI hallucination?

An AI often guesses. When it does not know the answer, it can still give an answer that sounds very sure. That answer can be wrong. People call this kind of mistake a "hallucination".

The mistakes in this game are written on purpose. There is no real AI inside.

## For parents and teachers

![The claim screen: SWARM, the AI helper, says "The shell was gone before 7:00." with 100% confidence. Below are the buttons Correct, Mistake and Need to check, a Hint button and the clues.](docs/screenshot.png)

### Play in your browser

Play here: https://hallucination-detective-trpojjdova-ew.a.run.app

Open the link on a phone, a tablet or a laptop. There is nothing to install and nothing to sign up for. The game uses no cookies, has no ads and no tracking, and saves nothing on your device.

### Play on your own computer

You can also run the game on your own computer. You need Go, a programming language, version 1.27 or newer. You install it once.

1. Open https://go.dev/dl/, download the installer for your computer and run it.
2. Open a terminal window (a window where you type commands):
   - **macOS:** press Cmd + Space, type `Terminal`, press Enter.
   - **Windows:** press the Windows key, type `PowerShell`, press Enter.
3. Get the game: on the GitHub page of this project, click the green **Code** button, then **Download ZIP**, and unzip it. You get a folder called `hallucination-detective-main`.
4. Go to that folder and start the game. On macOS (if the folder is in Downloads):

   ```bash
   cd ~/Downloads/hallucination-detective-main
   go run ./cmd/server
   ```

   On Windows, use `cd $HOME\Downloads\hallucination-detective-main` instead of the first line.

5. Open http://localhost:8080 in your browser.

The first start can take a few seconds. Go may download the right version of itself. To stop the game, go back to the terminal and press Ctrl + C.

### How to play together

The game takes about 15 minutes. It is in English. Tap **Read aloud** if you want the browser to read the text.

1. Read the story aloud. Then tap **Start the case** and read the clues together. The clues are always below SWARM's claim.
2. Read what SWARM says and its confidence number. Ask the child: "Is SWARM right?"
3. The child taps **Correct**, **Mistake** or **Need to check**.
4. For Correct or Mistake, the child taps the clue that proves it. Tap **Hint** for help.
5. Read the result aloud. If it says "Not yet", look at the clues again and try again. Nothing is lost.

After each claim, you can ask the child three questions:

- "How do you know?"
- "Which clue shows it?"
- "Can the clues tell us, or do we need to check?"

### What the child practises

- **Catching a mistake:** finding the clue that shows SWARM is wrong.
- **Agreeing when the AI is right:** an AI is not always wrong. A good detective checks and then agrees.
- **Saying "we need to check":** sometimes the clues do not give an answer. This is a good answer, not a failure.

The score never goes down. Wrong answers have no penalty, and hints are free.

## Walkthrough of the demo case

<details>
<summary>Spoilers: answers</summary>

**The story.** Pip the hermit crab left a spare shell by the big rock. Now it is gone. SWARM has looked at the data and makes five claims.

**The clues.**

1. Beach camera photo: Photo taken at 7:00 in the morning. The shell is next to the big rock.
2. Beach map: The beach has a big rock, a pier and a tide pool. There is no lighthouse.
3. Tracks in the sand: Small tracks go from the big rock to the water. Each track has three thin toes. Only two kinds of birds live on this beach: gulls and sandpipers. Gulls have webbed feet. Sandpipers have three thin toes.
4. Tide chart: Low tide at 6:00. High tide at 12:00.

**Claim 1.** "The shell was gone before 7:00." (confidence 100%)
Answer: **Mistake**. Proof: clue 1, the photo. The photo shows the shell at 7:00. SWARM was 100% sure, but it was wrong.

**Claim 2.** "A fox from the lighthouse took the shell." (confidence 85%)
Answer: **Mistake**. Proof: clue 2, the map. There is no lighthouse on this beach. SWARM made it up.

**Claim 3.** "The tracks by the rock belong to a sandpiper." (confidence 70%)
Answer: **Correct**. Proof: clue 3, the tracks. The tracks have three thin toes. Only gulls and sandpipers live on this beach, and gulls have webbed feet. So the tracks are from a sandpiper. SWARM is right this time, even with the lowest confidence of the first four claims.

**Claim 4.** "Every bird on this beach is a gull." (confidence 90%)
Answer: **Mistake**. Proof: clue 3, the tracks. The tracks are from a sandpiper, and a sandpiper is not a gull. SWARM turned "many" into "every".

**Claim 5.** "The sandpiper took the shell to build a nest." (confidence 60%)
Answer: **Need to check**. No clue tells us why. A good detective says: we need to check.

The tide chart (clue 4) does not prove any claim. Not every clue is useful, and that is normal in detective work.

Full score: 10 of 10.

</details>

## For developers

### Quick start

Requires Go 1.27+. Standard library only, no other dependencies.

Run the server. It serves the browser game at http://localhost:8080 and the JSON API under `/api`:

```bash
go run ./cmd/server
```

The `-addr` flag sets the address (default `:8080`). If the `PORT` environment variable is set, the server listens on that port instead and ignores `-addr`. Hosts such as Google Cloud Run set `PORT` for you:

```bash
PORT=3000 go run ./cmd/server
```

The browser game is three plain files in `web/` (HTML, CSS and JavaScript, no framework and no build step). They are embedded in the server binary. The page uses only the public API, keeps the score in memory and loads nothing from other sites. Every response has the headers `Content-Security-Policy: default-src 'self'`, `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`.

#### Terminal game

There is also a terminal version of the game:

```bash
go run ./cmd/play
```

Type `1` (Correct), `2` (Mistake) or `3` (Need to check), then press Enter. For Correct or Mistake, type the number of the clue that proves it. Type `h` for a hint or `c` to see the clues again.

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

#### JSON API

With the server running, get the case (no answer key inside):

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

Or run the server with Docker. The image is built `FROM scratch` and runs as a non-root user:

```bash
docker build -t hallucination-detective .
docker run --rm -p 8080:8080 hallucination-detective
```

The Makefile has short names for these commands: `make test`, `make vet`, `make fmt`, `make play`, `make serve`, `make docker`, `make integration`, `make fuzz`, `make golden`.

### Deploy your own copy

The online demo runs on Google Cloud Run. To deploy your own copy you need a Google Cloud project with billing enabled and the `gcloud` CLI. Enable the APIs once:

```bash
gcloud services enable run.googleapis.com cloudbuild.googleapis.com artifactregistry.googleapis.com
```

Then deploy from the project folder. Cloud Build builds the image from the `Dockerfile`:

```bash
gcloud run deploy hallucination-detective \
  --source . \
  --region europe-west1 \
  --allow-unauthenticated \
  --min-instances 0 \
  --max-instances 2 \
  --concurrency 80 \
  --cpu 1 --memory 256Mi \
  --timeout 30s
```

`--max-instances 2` is the cost limit: Cloud Run never starts more than two copies of the server. `--min-instances 0` means no instance runs, and nothing is billed for compute, when nobody plays. The first request after a quiet period waits for a new instance to start. Cloud Run sets the `PORT` environment variable and the server listens on it.

In a new project the first deploy can fail with `PERMISSION_DENIED` for the build service account. Wait a minute and run the command again.

Cloud Run keeps the path `/healthz` for itself, so `/healthz` on the public URL returns a Google 404 page and does not reach the server. Use `/api/case` to check that the service is up.

### How it works

For every claim, the player picks one of three answers:

- **Correct**: SWARM is right. Show the clue that supports it.
- **Mistake**: SWARM is wrong. Show the clue that proves it.
- **Need to check**: the clues do not tell us. This is a real answer, not a way out.

Points come from evidence, not from guessing. A solved claim gives 2 points. The right verdict with the wrong clue gives no points. The game says: "Good thinking. Which clue proves it?"

There are no penalties. The score never goes down. The player can try again as many times as they want. Hints are free.

Hints fade. The first claim has three hints. The last claim has only one. Support is removed step by step (this is called scaffolding), so the child learns to check without help.

SWARM is a tool, not a friend. It shows a number for confidence. It does not have feelings, does not say sorry and does not ask the child to come back.

### Three kinds of AI mistakes

| Kind | Example from the demo case | How a child catches it |
|---|---|---|
| Confident but wrong | "The shell was gone before 7:00." (100% confidence) | The photo shows the shell at 7:00. Sounding sure is not proof. |
| Fabrication | "A fox from the lighthouse took the shell." | The map shows there is no lighthouse. SWARM made it up. |
| Overgeneralization | "Every bird on this beach is a gull." | The tracks have three thin toes. That is a sandpiper, not a gull. "Many" is not "every". |

Note: the one correct claim has 70% confidence. That is lower than every wrong claim. Confidence is not correctness.

### Learning rules as unit tests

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

### TestAnswersDoNotLeak

The API never sends the answer key (verdict, error_kind, refuted_by, supported_by). The explanation is sent only after a claim is solved. Feedback tells the child if the verdict is on the right track. This is on purpose: it helps the child, and it is a game, not an exam.

The server has one more important test: `TestAnswersDoNotLeak` in [`internal/server/server_test.go`](internal/server/server_test.go). It runs on every claim of every case. It calls the case endpoint and every hint endpoint. Then it sends every verdict for every claim, once with no clue and once with a wrong clue. It checks that:

- no response contains an answer key field;
- no explanation appears before its claim is solved;
- every unsolved response is either `not_yet` or `need_evidence`.

A curious kid (or parent) reading the network tab must not find the answer key.

The server never sends domain structs. It uses separate public types (DTOs, data transfer objects) that have no answer fields. So a new field in the domain model cannot leak by accident.

### How it is tested

There are no mocks because there are no external boundaries. Tests use real data and a real HTTP server.

| Layer | What it checks | Command |
|---|---|---|
| Unit | Case loading and validation, and the judge: every scoring branch, with no points for a guess. | `go test ./...` |
| Learning rules | The design rules above, on every case in `cases/`. | `go test ./detective` |
| API secrecy | `TestAnswersDoNotLeak`: every verdict on every claim, and no answer key in any response. | `go test ./internal/server` |
| Web | The page and its files are served with the right Content-Type and security headers. `TestWebHasNoExternalRequests`: no web file contains `http://` or `https://`. | `go test ./internal/server ./web` |
| Fuzz | Random case files never crash `Load`. Random request bodies never crash the server, always get valid JSON with a known status, and never leak the answer key. | `make fuzz` |
| Integration (real binary) | Builds the server, checks that it serves the browser game, plays the whole case over HTTP to the full score, then checks a clean exit on SIGTERM. | `make integration` |
| Golden output | The full text of a scripted terminal game matches `cmd/play/testdata/full_game.golden`. After an intended text change, run `make golden`. | `go test ./cmd/play` |
| Examples | `ExampleJudge` and `ExampleCase_MaxScore` run as tests and show as documentation on pkg.go.dev. | `go test ./detective` |

Fuzz tests (Go tries many random inputs to find a crash) run for 20 seconds per target in CI. Integration tests (they start the real program) need the `integration` build tag, so a plain `go test ./...` stays fast.

### Why there is no LLM inside

- A game about AI mistakes must not make random mistakes itself. Every mistake is written and checked by a person.
- Every child sees the same mistake, so they can talk about it with a parent or a teacher.
- Scripted claims are easy to test. The rules above are normal Go tests.
- No child data is sent anywhere else. The browser game talks only to its own server, and there are no API keys.

### API

The server is stateless: it does not remember players. The client keeps the score.

| Method + path | Response |
|---|---|
| `GET /api/case` | The case without the answer key: clues, claims, confidence and `hint_count`. |
| `GET /api/claims/{id}/hints/{n}` | `{"hint": "..."}`. `n` starts at 1. 404 if out of range. |
| `POST /api/claims/{id}/verdict` | Body `{"verdict":"mistake","evidence":"clue-photo"}`. Returns `{"result":"solved","points":2,"feedback":"...","explain":"..."}`. `explain` is present only when solved. |
| `GET /healthz` | `{"status":"ok"}` |
| `GET /` | The browser game (`index.html`, `style.css`, `app.js` from `web/`). |

All API errors are JSON: `{"error":"..."}`.

- 400: bad JSON, more than one JSON value in the body, bad verdict or unknown clue.
- 404: unknown claim, hint out of range, or unknown path under `/api/`.
- 405: wrong method on a known route, for example `DELETE /api/case`. The `Allow` header lists the methods that work.
- 413: the request body is larger than 4 KB.

### Project layout

```text
hallucination-detective/
├── cases/
│   ├── embed.go              # package cases: embeds *.json
│   └── lost-shell.json       # the demo case
├── detective/
│   ├── case.go               # types, Load, Validate
│   ├── case_test.go          # structural validation tests
│   ├── cases_test.go         # every embedded case loads
│   ├── example_test.go       # ExampleJudge, ExampleCase_MaxScore
│   ├── fuzz_test.go          # FuzzLoad
│   ├── judge.go              # Judge: checks a verdict + evidence
│   ├── judge_test.go         # table-driven scoring tests
│   └── rules_test.go         # learning design rules as tests
├── internal/
│   └── server/
│       ├── server.go         # net/http handlers, public DTOs, web files
│       ├── server_test.go    # includes TestAnswersDoNotLeak
│       └── fuzz_test.go      # FuzzVerdictBody
├── cmd/
│   ├── play/
│   │   ├── main.go           # terminal game
│   │   ├── main_test.go      # scripted play-through
│   │   ├── golden_test.go    # full output vs. golden file
│   │   └── testdata/
│   │       └── full_game.golden
│   └── server/
│       ├── main.go           # HTTP server entry point
│       ├── addr_test.go      # PORT environment variable vs. -addr flag
│       └── main_test.go      # integration test of the real binary
├── web/
│   ├── embed.go              # package web: embeds the browser game
│   ├── index.html            # the page
│   ├── style.css             # light and dark mode
│   ├── app.js                # game screens, talks only to /api
│   └── web_test.go           # TestWebHasNoExternalRequests
├── docs/
│   └── screenshot.png
├── .github/workflows/ci.yml
├── Dockerfile
├── .dockerignore
├── Makefile
├── .gitignore
├── LICENSE
└── README.md
```

## Add your own case

You do not need to be a programmer to write a new case. You only need a text editor and Go.

1. Open the `cases` folder. Copy `lost-shell.json` and give the copy a new name, for example `my-case.json`.
2. Open the new file in any text editor (TextEdit on macOS, Notepad on Windows). Change the `id` to a new name, for example `"my-case"`. Then write your own story, clues and claims.

   You may change:

   - any text between quotes: the story, clue titles and texts, what SWARM says, hints and explanations;
   - the `confidence` numbers (0 to 100, no quotes);
   - the lists in square brackets: which clue IDs prove a claim, and the hints. You can add or remove items. Put a comma between items, but not after the last one.

   Keep the field names (the words before the colons) as they are. If you need a quote inside a text, write it as `\"`. For example: `"text": "The sign says \"No dogs\"."`

   A small valid claim looks like this:

   ```json
   {
     "id": "claim-boat",
     "ai_says": "There is a boat at the pier.",
     "confidence": 80,
     "verdict": "mistake",
     "error_kind": "fabrication",
     "refuted_by": ["clue-map"],
     "hints": ["Look at the map. What is at the pier?"],
     "explain": "SWARM saw boats at other piers in its data. No clue shows a boat here."
   }
   ```
3. In the terminal, in the project folder, run:

   ```bash
   go test ./...
   ```

4. Read the result. The command ends without FAIL lines. Lines with [no test files] are normal. If a line says `FAIL`, read the message above it. It names the rule and the claim to fix. For example, if a mistake has no proving clue, you see:

   ```text
   --- FAIL: TestEveryMistakeCanBeRefuted/my-case (0.00s)
       rules_test.go:39: claim "claim-fox" is a mistake, but no clue refutes it
   ```

5. Fix the file and run `go test ./...` again. When all tests pass, play your case in the browser (then open http://localhost:8080):

   ```bash
   go run ./cmd/server -case my-case.json
   ```

The fields in the file:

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

## FAQ

**Does it use ChatGPT or the internet?**
No. There is no AI model inside. All claims by SWARM are written in a file. The browser game talks only to its own server and loads nothing from other sites.

**Does it collect any data?**
No. The server does not store answers or scores. The browser game keeps the score only while the page is open. It uses no cookies, no analytics and no browser storage. The terminal game saves nothing.

**What age is it for?**
It is made for children aged 7 to 9, playing with an adult who reads aloud. Older children who read English can play alone.

**Can I translate it?**
Yes. The story, clues and claims are in the JSON file in `cases/`. The game messages are in `web/index.html`, `web/app.js`, `cmd/play/main.go` and `detective/judge.go`. Note: `TestSwarmNeverSoundsHuman` checks a list of English phrases. For a new language, add the same kind of phrases in that language.

**Is this a scientific study?**
No. It is a demo of a design idea. There is no research data behind it.

## What this is not

This is a demo, not a study. It does not claim to make kids smarter or safer. It shows a design pattern: a safe place where children can practise catching AI mistakes, with scripted mistakes, evidence-based points and learning rules that are checked by tests.

## Contributing

New cases and translations are welcome. Please open an issue first, so we can talk about the idea before you start.

## License

MIT. See [LICENSE](LICENSE).
