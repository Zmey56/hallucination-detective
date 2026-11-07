package detective

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

func validCase() *Case {
	return &Case{
		ID:    "test",
		Title: "Test",
		Intro: "A test case.",
		Clues: []Clue{
			{ID: "clue-a", Title: "A", Text: "Clue A."},
			{ID: "clue-b", Title: "B", Text: "Clue B."},
		},
		Claims: []Claim{
			{ID: "claim-m", AISays: "M.", Confidence: 90, Verdict: Mistake, ErrorKind: Fabrication,
				RefutedBy: []string{"clue-a"}, Hints: []string{"h"}, Explain: "e"},
			{ID: "claim-c", AISays: "C.", Confidence: 50, Verdict: Correct,
				SupportedBy: []string{"clue-b"}, Hints: []string{"h"}, Explain: "e"},
			{ID: "claim-n", AISays: "N.", Confidence: 40, Verdict: NeedToCheck,
				Hints: []string{"h"}, Explain: "e"},
		},
	}
}

func TestValidateAcceptsValidCase(t *testing.T) {
	if err := validCase().Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestValidateRejectsBrokenCases(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(c *Case)
		want   string // text the error must mention
	}{
		{"empty id", func(c *Case) { c.ID = "" }, "empty id"},
		{"empty title", func(c *Case) { c.Title = "" }, "empty title"},
		{"empty intro", func(c *Case) { c.Intro = "" }, "empty intro"},
		{"no clues", func(c *Case) { c.Clues = nil }, "no clues"},
		{"no claims", func(c *Case) { c.Claims = nil }, "no claims"},
		{"empty clue id", func(c *Case) { c.Clues[1].ID = "" }, "clue #2: empty id"},
		{"empty claim id", func(c *Case) { c.Claims[2].ID = "" }, "claim #3: empty id"},
		{"blank clue title", func(c *Case) { c.Clues[0].Title = "  " }, `clue "clue-a": empty title`},
		{"empty clue text", func(c *Case) { c.Clues[1].Text = "" }, `clue "clue-b": empty text`},
		{"blank hint", func(c *Case) { c.Claims[0].Hints = []string{"h", " "} }, `claim "claim-m": hint #2 is empty`},
		{"duplicate clue", func(c *Case) { c.Clues[1].ID = "clue-a" }, `clue "clue-a": duplicate`},
		{"duplicate claim", func(c *Case) { c.Claims[1].ID = "claim-m" }, `claim "claim-m": duplicate`},
		{"bad verdict", func(c *Case) { c.Claims[2].Verdict = "maybe" }, `claim "claim-n": invalid verdict`},
		{"confidence too high", func(c *Case) { c.Claims[0].Confidence = 101 }, `claim "claim-m": confidence`},
		{"confidence negative", func(c *Case) { c.Claims[0].Confidence = -1 }, `claim "claim-m": confidence`},
		{"mistake without kind", func(c *Case) { c.Claims[0].ErrorKind = "" }, `claim "claim-m": mistake needs`},
		{"mistake with bad kind", func(c *Case) { c.Claims[0].ErrorKind = "typo" }, `claim "claim-m": mistake needs`},
		{"kind on correct", func(c *Case) { c.Claims[1].ErrorKind = Fabrication }, `claim "claim-c": error_kind`},
		{"unknown refuting clue", func(c *Case) { c.Claims[0].RefutedBy = []string{"clue-x"} }, `claim "claim-m": unknown clue "clue-x"`},
		{"unknown supporting clue", func(c *Case) { c.Claims[1].SupportedBy = []string{"clue-x"} }, `claim "claim-c": unknown clue "clue-x"`},
		{"refuted_by on correct", func(c *Case) { c.Claims[1].RefutedBy = []string{"clue-a"} }, `claim "claim-c": refuted_by`},
		{"supported_by on mistake", func(c *Case) { c.Claims[0].SupportedBy = []string{"clue-b"} }, `claim "claim-m": supported_by`},
		{"no hints", func(c *Case) { c.Claims[2].Hints = nil }, `claim "claim-n": needs at least one hint`},
		{"empty ai_says", func(c *Case) { c.Claims[1].AISays = "" }, `claim "claim-c": empty ai_says`},
		{"empty explain", func(c *Case) { c.Claims[1].Explain = "" }, `claim "claim-c": empty explain`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := validCase()
			tt.mutate(c)
			err := c.Validate()
			if err == nil {
				t.Fatal("Validate() = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Validate() = %q, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestValidateReportsAllProblems(t *testing.T) {
	c := validCase()
	c.Claims[0].Confidence = 200
	c.Claims[1].Explain = ""
	err := c.Validate()
	for _, want := range []string{"claim-m", "claim-c"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Validate() = %v, want it to mention %q", err, want)
		}
	}
}

func TestLoad(t *testing.T) {
	valid, err := json.Marshal(validCase())
	if err != nil {
		t.Fatal(err)
	}
	broken := validCase()
	broken.Title = ""
	invalid, err := json.Marshal(broken)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		data string
		want string // empty means no error
	}{
		{"valid", string(valid), ""},
		{"trailing newline", string(valid) + "\n", ""},
		{"trailing object", string(valid) + "{}", "unexpected data after the case object"},
		{"trailing garbage", string(valid) + " xyz", "unexpected data after the case object"},
		{"unknown field", `{"id":"test","cheat":true}`, `unknown field "cheat"`},
		{"invalid case", string(invalid), "empty title"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{"case.json": {Data: []byte(tt.data)}}
			_, err := Load(fsys, "case.json")
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("Load() = %v, want nil", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("Load() = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestMaxScore(t *testing.T) {
	if got, want := validCase().MaxScore(), 3*solvedPoints; got != want {
		t.Errorf("MaxScore() = %d, want %d", got, want)
	}
}

func TestLookup(t *testing.T) {
	c := validCase()
	if cm, ok := c.Claim("claim-c"); !ok || cm.Verdict != Correct {
		t.Errorf("Claim(claim-c) = %v, %v", cm, ok)
	}
	if _, ok := c.Claim("nope"); ok {
		t.Error("Claim(nope) found something")
	}
	if cl, ok := c.Clue("clue-b"); !ok || cl.Title != "B" {
		t.Errorf("Clue(clue-b) = %v, %v", cl, ok)
	}
	if _, ok := c.Clue("nope"); ok {
		t.Error("Clue(nope) found something")
	}
}
