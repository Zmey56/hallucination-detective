// Package server serves a detective case as a small JSON API.
// It is stateless: the client keeps the score.
//
// The API never sends the answer key (verdict, error_kind, refuted_by,
// supported_by). The explanation is sent only after a claim is solved.
// Feedback tells the child if the verdict is on the right track. This is on
// purpose: it helps the child, and it is a game, not an exam.
package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Zmey56/hallucination-detective/detective"
)

const maxBodyBytes = 4 << 10

// Public DTOs. Domain structs are never sent, so answer fields cannot leak
// by accident when someone adds a field to the domain model.

type publicClue struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type publicClaim struct {
	ID         string `json:"id"`
	AISays     string `json:"ai_says"`
	Confidence int    `json:"confidence"`
	HintCount  int    `json:"hint_count"`
}

type publicCase struct {
	ID     string        `json:"id"`
	Title  string        `json:"title"`
	Intro  string        `json:"intro"`
	Clues  []publicClue  `json:"clues"`
	Claims []publicClaim `json:"claims"`
}

type verdictRequest struct {
	Verdict  detective.Verdict `json:"verdict"`
	Evidence string            `json:"evidence"`
}

type verdictResponse struct {
	Result   detective.Result `json:"result"`
	Points   int              `json:"points"`
	Feedback string           `json:"feedback"`
	Explain  string           `json:"explain,omitempty"`
}

type server struct {
	c *detective.Case
}

// New returns an http.Handler that serves case c.
func New(c *detective.Case) http.Handler {
	s := &server{c: c}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/case", s.getCase)
	mux.HandleFunc("GET /api/claims/{id}/hints/{n}", s.getHint)
	mux.HandleFunc("POST /api/claims/{id}/verdict", s.postVerdict)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	// Unknown API paths get a JSON 404. The pattern is GET-only, so a wrong
	// method on a known route still gets the mux's own plain-text 405.
	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	return mux
}

func (s *server) getCase(w http.ResponseWriter, r *http.Request) {
	pc := publicCase{ID: s.c.ID, Title: s.c.Title, Intro: s.c.Intro}
	for _, cl := range s.c.Clues {
		pc.Clues = append(pc.Clues, publicClue{ID: cl.ID, Title: cl.Title, Text: cl.Text})
	}
	for _, cm := range s.c.Claims {
		pc.Claims = append(pc.Claims, publicClaim{
			ID: cm.ID, AISays: cm.AISays, Confidence: cm.Confidence, HintCount: len(cm.Hints),
		})
	}
	writeJSON(w, http.StatusOK, pc)
}

func (s *server) getHint(w http.ResponseWriter, r *http.Request) {
	claim, ok := s.c.Claim(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, detective.ErrNoSuchClaim.Error())
		return
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 || n > len(claim.Hints) {
		writeError(w, http.StatusNotFound, "no such hint")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"hint": claim.Hints[n-1]})
}

func (s *server) postVerdict(w http.ResponseWriter, r *http.Request) {
	var req verdictRequest
	if err := decodeBody(w, r, &req); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
			return
		}
		writeError(w, http.StatusBadRequest, "bad request body")
		return
	}

	out, err := detective.Judge(s.c, r.PathValue("id"), req.Verdict, req.Evidence)
	switch {
	case errors.Is(err, detective.ErrNoSuchClaim):
		writeError(w, http.StatusNotFound, err.Error())
		return
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, verdictResponse{
		Result: out.Result, Points: out.Points, Feedback: out.Feedback, Explain: out.Explain,
	})
}

// decodeBody reads exactly one JSON object from a body of at most 4 KB.
func decodeBody(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	switch err := dec.Decode(&json.RawMessage{}); err {
	case io.EOF:
		return nil
	case nil:
		return errors.New("unexpected data after the JSON object")
	default:
		return err
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
