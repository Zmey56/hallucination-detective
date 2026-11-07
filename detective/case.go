// Package detective holds the core of the game. An AI character makes
// scripted claims about a case. The player checks the clues, gives a verdict
// and names the clue that proves it. Points come from evidence, not guessing.
package detective

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
)

// Verdict is the player's answer about one claim.
type Verdict string

const (
	// Correct means the AI claim is true, and a clue supports it.
	Correct Verdict = "correct"
	// Mistake means the AI claim is false, and a clue refutes it.
	Mistake Verdict = "mistake"
	// NeedToCheck means no clue can settle the claim.
	NeedToCheck Verdict = "need_to_check"
)

// Valid reports whether v is one of the known verdicts.
func (v Verdict) Valid() bool {
	return v == Correct || v == Mistake || v == NeedToCheck
}

// ErrorKind names the type of AI mistake a wrong claim teaches.
type ErrorKind string

const (
	// Fabrication invents something that is not there.
	Fabrication ErrorKind = "fabrication"
	// ConfidentWrong sounds sure, but the clues say otherwise.
	ConfidentWrong ErrorKind = "confident_wrong"
	// Overgeneralization turns "some" into "all".
	Overgeneralization ErrorKind = "overgeneralization"
)

// Valid reports whether k is one of the known error kinds.
func (k ErrorKind) Valid() bool {
	return k == Fabrication || k == ConfidentWrong || k == Overgeneralization
}

// Clue is a piece of evidence the player can read.
type Clue struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Claim is one statement made by the AI character.
type Claim struct {
	ID          string    `json:"id"`
	AISays      string    `json:"ai_says"`
	Confidence  int       `json:"confidence"`             // 0..100, shown to the player
	Verdict     Verdict   `json:"verdict"`                // the answer — never sent to the client
	ErrorKind   ErrorKind `json:"error_kind,omitempty"`   // only for Mistake
	RefutedBy   []string  `json:"refuted_by,omitempty"`   // clue IDs that prove a Mistake
	SupportedBy []string  `json:"supported_by,omitempty"` // clue IDs that prove a Correct claim
	Hints       []string  `json:"hints"`
	Explain     string    `json:"explain"` // why SWARM got it wrong/right, shown only after solving
}

// Case is one detective story: clues plus the claims to check.
type Case struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Intro  string  `json:"intro"`
	Clues  []Clue  `json:"clues"`
	Claims []Claim `json:"claims"`
}

// Load reads one case from fsys and validates it.
func Load(fsys fs.FS, name string) (*Case, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var c Case
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := dec.Decode(&json.RawMessage{}); err != io.EOF {
		return nil, fmt.Errorf("%s: unexpected data after the case object", name)
	}
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &c, nil
}

// LoadAll loads every *.json file in the root of fsys, sorted by name.
func LoadAll(fsys fs.FS) ([]*Case, error) {
	names, err := fs.Glob(fsys, "*.json")
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	var all []*Case
	for _, name := range names {
		c, err := Load(fsys, name)
		if err != nil {
			return nil, err
		}
		all = append(all, c)
	}
	return all, nil
}

// Validate checks the structure of the case and returns all problems found.
// It does not check the learning rules; those live in rules_test.go.
func (c *Case) Validate() error {
	var errs []error
	add := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(format, args...))
	}

	if c.ID == "" {
		add("case: empty id")
	}
	if c.Title == "" {
		add("case %q: empty title", c.ID)
	}
	if c.Intro == "" {
		add("case %q: empty intro", c.ID)
	}
	if len(c.Clues) == 0 {
		add("case %q: no clues", c.ID)
	}
	if len(c.Claims) == 0 {
		add("case %q: no claims", c.ID)
	}

	clues := map[string]bool{}
	for i, cl := range c.Clues {
		if cl.ID == "" {
			add("clue #%d: empty id", i+1)
		}
		if clues[cl.ID] {
			add("clue %q: duplicate id", cl.ID)
		}
		clues[cl.ID] = true
		if strings.TrimSpace(cl.Title) == "" {
			add("clue %q: empty title", cl.ID)
		}
		if strings.TrimSpace(cl.Text) == "" {
			add("clue %q: empty text", cl.ID)
		}
	}

	claims := map[string]bool{}
	for i, cm := range c.Claims {
		id := cm.ID
		if id == "" {
			add("claim #%d: empty id", i+1)
		}
		if claims[id] {
			add("claim %q: duplicate id", id)
		}
		claims[id] = true

		if !cm.Verdict.Valid() {
			add("claim %q: invalid verdict %q", id, cm.Verdict)
		}
		if cm.Confidence < 0 || cm.Confidence > 100 {
			add("claim %q: confidence %d is not in 0..100", id, cm.Confidence)
		}
		if cm.Verdict == Mistake && !cm.ErrorKind.Valid() {
			add("claim %q: mistake needs a valid error_kind, got %q", id, cm.ErrorKind)
		}
		if cm.Verdict != Mistake && cm.ErrorKind != "" {
			add("claim %q: error_kind is only for mistakes", id)
		}
		if cm.Verdict != Mistake && len(cm.RefutedBy) > 0 {
			add("claim %q: refuted_by is only for mistakes", id)
		}
		if cm.Verdict != Correct && len(cm.SupportedBy) > 0 {
			add("claim %q: supported_by is only for correct claims", id)
		}
		for _, ref := range slices.Concat(cm.RefutedBy, cm.SupportedBy) {
			if !clues[ref] {
				add("claim %q: unknown clue %q", id, ref)
			}
		}
		if len(cm.Hints) == 0 {
			add("claim %q: needs at least one hint", id)
		}
		for j, h := range cm.Hints {
			if strings.TrimSpace(h) == "" {
				add("claim %q: hint #%d is empty", id, j+1)
			}
		}
		if cm.AISays == "" {
			add("claim %q: empty ai_says", id)
		}
		if cm.Explain == "" {
			add("claim %q: empty explain", id)
		}
	}
	return errors.Join(errs...)
}

// MaxScore returns the score for solving every claim in the case.
func (c *Case) MaxScore() int {
	return solvedPoints * len(c.Claims)
}

// Claim returns the claim with the given ID.
func (c *Case) Claim(id string) (*Claim, bool) {
	for i := range c.Claims {
		if c.Claims[i].ID == id {
			return &c.Claims[i], true
		}
	}
	return nil, false
}

// Clue returns the clue with the given ID.
func (c *Case) Clue(id string) (*Clue, bool) {
	for i := range c.Clues {
		if c.Clues[i].ID == id {
			return &c.Clues[i], true
		}
	}
	return nil, false
}
