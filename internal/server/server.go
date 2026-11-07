// Package server serves a detective case as a small JSON API under /api,
// and the browser game (package web) at /. It is stateless: the client keeps
// the score.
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
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/Zmey56/hallucination-detective/detective"
	"github.com/Zmey56/hallucination-detective/web"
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

	// The browser game. Only exact file paths are routed, so other paths
	// keep the mux's normal 404, and API routing errors do not change.
	static := http.FileServerFS(web.FS)
	mux.Handle("GET /{$}", static)
	files, err := fs.ReadDir(web.FS, ".")
	if err != nil {
		panic(err) // cannot happen: the files are embedded
	}
	for _, f := range files {
		mux.Handle("GET /"+f.Name(), static)
	}
	return securityHeaders(jsonErrors(mux))
}

// securityHeaders is set on every response. The page may load only its own
// files, the browser must not guess content types, and no referrer is sent.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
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
	if err := decodeBody(r, &req); err != nil {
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

// jsonErrors turns the mux's plain-text 404 and 405 replies into JSON, so
// all API errors look the same. It also limits API request bodies to 4 KB.
// Only /api/ and /healthz are touched, so other pages served from the same
// mux later keep the normal replies.
func jsonErrors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		// The limit gets the original writer, not the wrapper: net/http can
		// then close the connection after a 413.
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(&jsonErrorWriter{ResponseWriter: w}, r)
	})
}

var routingErrors = map[int]string{
	http.StatusNotFound:         "not found",
	http.StatusMethodNotAllowed: "method not allowed",
}

// jsonErrorWriter replaces a non-JSON 404 or 405 with a JSON error.
// Headers set before WriteHeader, such as Allow, are kept.
type jsonErrorWriter struct {
	http.ResponseWriter
	replaced bool // the JSON error is written; drop the mux's own text
}

func (w *jsonErrorWriter) WriteHeader(status int) {
	msg, ok := routingErrors[status]
	if !ok || w.Header().Get("Content-Type") == "application/json" {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	w.replaced = true
	w.Header().Del("Content-Length")
	writeError(w.ResponseWriter, status, msg)
}

func (w *jsonErrorWriter) Write(b []byte) (int, error) {
	if w.replaced {
		return len(b), nil
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the real writer.
func (w *jsonErrorWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// decodeBody reads exactly one JSON object from the request body.
// The 4 KB limit is set by jsonErrors.
func decodeBody(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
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
