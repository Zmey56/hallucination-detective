package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Zmey56/hallucination-detective/cases"
	"github.com/Zmey56/hallucination-detective/detective"
	"github.com/Zmey56/hallucination-detective/internal/server"
)

// FuzzVerdictBody sends random request bodies to the verdict endpoint of
// every claim. The server must never panic, must answer with valid JSON and
// a known status, and must never send the answer key.
func FuzzVerdictBody(f *testing.F) {
	c, err := detective.Load(cases.FS, "lost-shell.json")
	if err != nil {
		f.Fatal(err)
	}
	h := server.New(c)
	answerKeys := map[string]bool{"verdict": true, "error_kind": true, "refuted_by": true, "supported_by": true}
	allowed := map[int]bool{
		http.StatusOK: true, http.StatusBadRequest: true,
		http.StatusNotFound: true, http.StatusRequestEntityTooLarge: true,
	}

	f.Add(`{"verdict":"mistake","evidence":"clue-photo"}`)
	f.Add(`{"verdict":"correct","evidence":"clue-tracks"}`)
	f.Add(`{"verdict":"need_to_check"}`)
	f.Add(`{"verdict":"mistake"}`)
	f.Add(`{"verdict":"maybe","evidence":"clue-x"}`)
	f.Add(`{"verdict":null,"evidence":7}`)
	f.Add(`{"verdict":"mistake","cheat":true}`)
	f.Add(`{"verdict":"mistake"} {"verdict":"correct"}`)
	f.Add(`{"verdict":"mistake","evidence":"` + strings.Repeat("a", 5000) + `"}`)
	f.Add("{\"verdict\":\"mistake\",\"evidence\":\"\xff\xfe\"}")
	f.Add(`[`)
	f.Add(``)

	f.Fuzz(func(t *testing.T, body string) {
		for _, cm := range c.Claims {
			req := httptest.NewRequest("POST", "/api/claims/"+cm.ID+"/verdict", strings.NewReader(body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if !allowed[rec.Code] {
				t.Fatalf("%s: status %d", cm.ID, rec.Code)
			}
			raw := rec.Body.Bytes()
			var v any
			if err := json.Unmarshal(raw, &v); err != nil {
				t.Fatalf("%s: response is not JSON: %q", cm.ID, raw)
			}
			solved := false
			if m, ok := v.(map[string]any); ok {
				solved = m["result"] == string(detective.Solved)
			}
			walk(v, func(key string) {
				if answerKeys[key] || (key == "explain" && !solved) {
					t.Fatalf("%s: response leaks key %q: %s", cm.ID, key, raw)
				}
			})
		}
	})
}
