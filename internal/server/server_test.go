package server_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Zmey56/hallucination-detective/cases"
	"github.com/Zmey56/hallucination-detective/detective"
	"github.com/Zmey56/hallucination-detective/internal/server"
)

func setup(t *testing.T) (*detective.Case, *httptest.Server) {
	t.Helper()
	c, err := detective.Load(cases.FS, "lost-shell.json")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.New(c))
	t.Cleanup(ts.Close)
	return c, ts
}

func do(t *testing.T, ts *httptest.Server, method, path, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	// The mux writes its own plain-text 405 reply; every other response is JSON.
	if ct := resp.Header.Get("Content-Type"); resp.StatusCode != http.StatusMethodNotAllowed && ct != "application/json" {
		t.Errorf("%s %s: Content-Type = %q", method, path, ct)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(b)
}

// A curious kid (or parent) reading the network tab must not find the answers.
func TestAnswersDoNotLeak(t *testing.T) {
	c, ts := setup(t)
	secretKeys := map[string]bool{
		"verdict": true, "error_kind": true, "refuted_by": true, "supported_by": true, "explain": true,
	}

	var bodies []string
	_, body := do(t, ts, "GET", "/api/case", "")
	bodies = append(bodies, body)
	for _, cm := range c.Claims {
		for n := range len(cm.Hints) {
			_, body := do(t, ts, "GET", fmt.Sprintf("/api/claims/%s/hints/%d", cm.ID, n+1), "")
			bodies = append(bodies, body)
		}
	}
	_, body = do(t, ts, "POST", "/api/claims/claim-time/verdict", `{"verdict":"correct"}`)
	if !strings.Contains(body, `"not_yet"`) {
		t.Fatalf("want not_yet, got %s", body)
	}
	bodies = append(bodies, body)
	_, body = do(t, ts, "POST", "/api/claims/claim-time/verdict", `{"verdict":"mistake","evidence":"clue-tide"}`)
	if !strings.Contains(body, `"need_evidence"`) {
		t.Fatalf("want need_evidence, got %s", body)
	}
	bodies = append(bodies, body)

	for _, body := range bodies {
		var v any
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatalf("bad JSON %q: %v", body, err)
		}
		walk(v, func(key string) {
			if secretKeys[key] {
				t.Errorf("response leaks key %q: %s", key, body)
			}
		})
		for _, cm := range c.Claims {
			if strings.Contains(body, cm.Explain) {
				t.Errorf("response leaks explain of %q: %s", cm.ID, body)
			}
		}
	}
}

// walk calls fn for every object key in v, at any depth.
func walk(v any, fn func(key string)) {
	switch v := v.(type) {
	case map[string]any:
		for k, child := range v {
			fn(k)
			walk(child, fn)
		}
	case []any:
		for _, child := range v {
			walk(child, fn)
		}
	}
}

func TestGetCase(t *testing.T) {
	c, ts := setup(t)
	status, body := do(t, ts, "GET", "/api/case", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	var got struct {
		ID     string `json:"id"`
		Clues  []any  `json:"clues"`
		Claims []struct {
			ID        string `json:"id"`
			HintCount int    `json:"hint_count"`
		} `json:"claims"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != c.ID || len(got.Clues) != len(c.Clues) || len(got.Claims) != len(c.Claims) {
		t.Errorf("unexpected case: %s", body)
	}
	if got.Claims[0].HintCount != len(c.Claims[0].Hints) {
		t.Errorf("hint_count = %d, want %d", got.Claims[0].HintCount, len(c.Claims[0].Hints))
	}
}

func TestRoutes(t *testing.T) {
	_, ts := setup(t)
	tests := []struct {
		name, method, path, body string
		status                   int
		want                     string
	}{
		{"health", "GET", "/healthz", "", 200, `"status":"ok"`},
		{"first hint", "GET", "/api/claims/claim-time/hints/1", "", 200, `"hint":"Look for a clue with a time on it."`},
		{"last hint", "GET", "/api/claims/claim-time/hints/3", "", 200, `"hint":"What does the photo show at 7:00?"`},
		{"hint too high", "GET", "/api/claims/claim-time/hints/4", "", 404, `"error"`},
		{"hint zero", "GET", "/api/claims/claim-time/hints/0", "", 404, `"error"`},
		{"hint not a number", "GET", "/api/claims/claim-time/hints/x", "", 404, `"error"`},
		{"hint unknown claim", "GET", "/api/claims/nope/hints/1", "", 404, `"error"`},
		{"verdict solved", "POST", "/api/claims/claim-time/verdict", `{"verdict":"mistake","evidence":"clue-photo"}`,
			200, `"result":"solved","points":2`},
		{"verdict need to check", "POST", "/api/claims/claim-why/verdict", `{"verdict":"need_to_check"}`,
			200, `"result":"solved"`},
		{"verdict unknown claim", "POST", "/api/claims/nope/verdict", `{"verdict":"mistake"}`, 404, `"error"`},
		{"verdict bad value", "POST", "/api/claims/claim-time/verdict", `{"verdict":"maybe"}`, 400, `"error"`},
		{"verdict unknown clue", "POST", "/api/claims/claim-time/verdict", `{"verdict":"mistake","evidence":"clue-x"}`,
			400, `"error"`},
		{"verdict unknown field", "POST", "/api/claims/claim-time/verdict", `{"verdict":"mistake","cheat":true}`,
			400, `"error"`},
		{"verdict bad json", "POST", "/api/claims/claim-time/verdict", `{`, 400, `"error"`},
		{"verdict body too big", "POST", "/api/claims/claim-time/verdict",
			`{"verdict":"mistake","evidence":"` + strings.Repeat("a", 5000) + `"}`, 400, `"error"`},
		{"wrong method", "DELETE", "/api/case", "", 405, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := do(t, ts, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Errorf("status = %d, want %d (body %s)", status, tt.status, body)
			}
			if !strings.Contains(body, tt.want) {
				t.Errorf("body = %s, want it to contain %s", body, tt.want)
			}
		})
	}
}
