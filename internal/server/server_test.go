package server_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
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
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("%s %s: Content-Type = %q", method, path, ct)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(b)
}

// A curious kid (or parent) reading the network tab must not find the
// answer key. Feedback may say that a verdict is on the right track; that is
// on purpose. The explanation is sent only after a claim is solved.
func TestAnswersDoNotLeak(t *testing.T) {
	all, err := detective.LoadAll(cases.FS)
	if err != nil {
		t.Fatal(err)
	}
	answerKeys := map[string]bool{"verdict": true, "error_kind": true, "refuted_by": true, "supported_by": true}
	verdicts := []detective.Verdict{detective.Correct, detective.Mistake, detective.NeedToCheck}

	for _, c := range all {
		t.Run(c.ID, func(t *testing.T) {
			ts := httptest.NewServer(server.New(c))
			defer ts.Close()

			// check fails if body shows the answer key, or any explanation
			// except the one for solved (nil means nothing is solved).
			check := func(body string, solved *detective.Claim) {
				t.Helper()
				var v any
				if err := json.Unmarshal([]byte(body), &v); err != nil {
					t.Fatalf("bad JSON %q: %v", body, err)
				}
				walk(v, func(key string) {
					if answerKeys[key] || (key == "explain" && solved == nil) {
						t.Errorf("response leaks key %q: %s", key, body)
					}
				})
				for _, cm := range c.Claims {
					if (solved == nil || cm.ID != solved.ID) && strings.Contains(body, cm.Explain) {
						t.Errorf("response leaks explain of %q: %s", cm.ID, body)
					}
				}
			}

			_, body := do(t, ts, "GET", "/api/case", "")
			check(body, nil)
			for _, cm := range c.Claims {
				for n := range len(cm.Hints) {
					_, body := do(t, ts, "GET", fmt.Sprintf("/api/claims/%s/hints/%d", cm.ID, n+1), "")
					check(body, nil)
				}
			}

			// Every verdict on every claim, with no evidence and with a wrong clue.
			for i := range c.Claims {
				cm := &c.Claims[i]
				for _, v := range verdicts {
					for _, evidence := range []string{"", wrongClue(c, cm)} {
						req, _ := json.Marshal(map[string]string{"verdict": string(v), "evidence": evidence})
						_, body := do(t, ts, "POST", "/api/claims/"+cm.ID+"/verdict", string(req))
						var resp struct {
							Result detective.Result `json:"result"`
						}
						if err := json.Unmarshal([]byte(body), &resp); err != nil {
							t.Fatalf("bad JSON %q: %v", body, err)
						}
						switch resp.Result {
						case detective.NotYet, detective.NeedEvidence:
							check(body, nil)
						case detective.Solved:
							// Only "need to check" can be solved without a proving clue.
							if cm.Verdict != detective.NeedToCheck {
								t.Errorf("%s %s with evidence %q: solved without proof", cm.ID, v, evidence)
							}
							check(body, cm)
						default:
							t.Errorf("%s %s: unexpected result %q", cm.ID, v, resp.Result)
						}
					}
				}
			}
		})
	}
}

// wrongClue returns a clue that does not prove cm, or "" if every clue does.
func wrongClue(c *detective.Case, cm *detective.Claim) string {
	for _, cl := range c.Clues {
		if !slices.Contains(cm.RefutedBy, cl.ID) && !slices.Contains(cm.SupportedBy, cl.ID) {
			return cl.ID
		}
	}
	return ""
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
		{"verdict trailing newline", "POST", "/api/claims/claim-time/verdict",
			`{"verdict":"mistake","evidence":"clue-photo"}` + "\n", 200, `"result":"solved"`},
		{"verdict trailing garbage", "POST", "/api/claims/claim-time/verdict",
			`{"verdict":"mistake","evidence":"clue-photo"} xyz`, 400, `"error"`},
		{"verdict second object", "POST", "/api/claims/claim-time/verdict",
			`{"verdict":"mistake","evidence":"clue-photo"}{"verdict":"correct"}`, 400, `"error"`},
		{"verdict body too big", "POST", "/api/claims/claim-time/verdict",
			`{"verdict":"mistake","evidence":"` + strings.Repeat("a", 5000) + `"}`, 413, `"error"`},
		{"verdict trailing spaces too big", "POST", "/api/claims/claim-time/verdict",
			`{"verdict":"mistake","evidence":"clue-photo"}` + strings.Repeat(" ", 5000), 413, `"error"`},
		{"unknown api path", "GET", "/api/nope", "", 404, `"error":"not found"`},
		{"wrong method", "DELETE", "/api/case", "", 405, `"error":"method not allowed"`},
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

// Routing errors from the mux must be JSON too, and keep the Allow header.
// Paths outside the API keep the mux's normal plain-text replies.
func TestRoutingErrorsAreJSON(t *testing.T) {
	_, ts := setup(t)
	tests := []struct {
		method, path string
		status       int
		contentType  string
		body         string
		allow        string // must be contained in the Allow header
	}{
		{"POST", "/api/nope", 404, "application/json", `{"error":"not found"}`, ""},
		{"GET", "/api/nope", 404, "application/json", `{"error":"not found"}`, ""},
		{"GET", "/api/claims/claim-time/verdict", 405, "application/json", `{"error":"method not allowed"}`, "POST"},
		{"DELETE", "/api/case", 405, "application/json", `{"error":"method not allowed"}`, "GET"},
		{"POST", "/healthz", 405, "application/json", `{"error":"method not allowed"}`, "GET"},
		{"GET", "/nope", 404, "text/plain; charset=utf-8", "404 page not found", ""},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, ts.URL+tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			b, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != tt.status {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.status)
			}
			if ct := resp.Header.Get("Content-Type"); ct != tt.contentType {
				t.Errorf("Content-Type = %q, want %q", ct, tt.contentType)
			}
			if got := strings.TrimSpace(string(b)); got != tt.body {
				t.Errorf("body = %q, want %q", got, tt.body)
			}
			if allow := resp.Header.Get("Allow"); !strings.Contains(allow, tt.allow) {
				t.Errorf("Allow = %q, want it to contain %q", allow, tt.allow)
			}
		})
	}
}

// An oversized body must get 413 and close the connection, so the client
// does not send the rest of the body on a connection the server reuses.
func TestOversizedBodyClosesConnection(t *testing.T) {
	_, ts := setup(t)
	body := `{"verdict":"mistake","evidence":"` + strings.Repeat("a", 5000) + `"}`
	resp, err := ts.Client().Post(ts.URL+"/api/claims/claim-time/verdict", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", resp.StatusCode)
	}
	// The client moves "Connection: close" from the header to resp.Close.
	if !resp.Close {
		t.Error("response has no \"Connection: close\"")
	}
}

// The browser game is served by the same handler as the API.
func TestWebFiles(t *testing.T) {
	_, ts := setup(t)
	tests := []struct {
		path, contentType, want string
	}{
		{"/", "text/html; charset=utf-8", "<title>Hallucination Detective</title>"},
		{"/style.css", "text/css; charset=utf-8", "prefers-color-scheme"},
		{"/app.js", "text/javascript; charset=utf-8", `fetch("/api"`},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			resp, err := ts.Client().Get(ts.URL + tt.path)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			b, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", resp.StatusCode)
			}
			if ct := resp.Header.Get("Content-Type"); ct != tt.contentType {
				t.Errorf("Content-Type = %q, want %q", ct, tt.contentType)
			}
			if !strings.Contains(string(b), tt.want) {
				t.Errorf("body does not contain %q", tt.want)
			}
		})
	}
}

func TestSecurityHeaders(t *testing.T) {
	_, ts := setup(t)
	want := map[string]string{
		"Content-Security-Policy": "default-src 'self'",
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
	}
	for _, path := range []string{"/", "/app.js", "/api/case", "/api/nope", "/healthz", "/nope"} {
		t.Run(path, func(t *testing.T) {
			resp, err := ts.Client().Get(ts.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			for k, v := range want {
				if got := resp.Header.Get(k); got != v {
					t.Errorf("%s = %q, want %q", k, got, v)
				}
			}
		})
	}
}
