//go:build integration

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Zmey56/hallucination-detective/cases"
	"github.com/Zmey56/hallucination-detective/detective"
)

// TestServerBinary builds the real server, plays the demo case over HTTP
// and checks the graceful shutdown on SIGTERM.
func TestServerBinary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs SIGTERM")
	}

	bin := filepath.Join(t.TempDir(), "server")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	addr := freeAddr(t)
	var logs bytes.Buffer
	cmd := exec.Command(bin, "-addr", addr)
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	base := "http://" + addr
	waitHealthy(t, base, exited)

	// The same binary serves the browser game. The request closes its
	// connection: reusing it lets the client leave a spare connection open,
	// and the shutdown check below would wait for it.
	req, err := http.NewRequest("GET", base+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Close = true
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); resp.StatusCode != http.StatusOK || !strings.HasPrefix(ct, "text/html") {
		t.Errorf("GET /: status %d, Content-Type %q", resp.StatusCode, ct)
	}

	// Solve every claim with a proving clue and add up the points.
	c, err := detective.Load(cases.FS, "lost-shell.json")
	if err != nil {
		t.Fatal(err)
	}
	score := 0
	for _, cm := range c.Claims {
		evidence := ""
		switch cm.Verdict {
		case detective.Mistake:
			evidence = cm.RefutedBy[0]
		case detective.Correct:
			evidence = cm.SupportedBy[0]
		}
		body, _ := json.Marshal(map[string]string{"verdict": string(cm.Verdict), "evidence": evidence})
		resp, err := http.Post(base+"/api/claims/"+cm.ID+"/verdict", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		var out struct {
			Result string `json:"result"`
			Points int    `json:"points"`
		}
		err = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if out.Result != string(detective.Solved) {
			t.Errorf("%s: result %q, want solved", cm.ID, out.Result)
		}
		score += out.Points
	}
	if score != c.MaxScore() {
		t.Errorf("score = %d, want MaxScore() = %d", score, c.MaxScore())
	}

	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-exited:
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			t.Fatalf("exit code %d, want 0\n%s", exitErr.ExitCode(), logs.String())
		} else if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("server did not exit within 5s after SIGTERM\n%s", logs.String())
	}
	if !strings.Contains(logs.String(), "shutting down") {
		t.Errorf("log does not contain %q:\n%s", "shutting down", logs.String())
	}
}

// freeAddr asks the OS for a free port, then closes the listener so the
// server can use it.
func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func waitHealthy(t *testing.T, base string, exited <-chan error) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-exited:
			t.Fatalf("server exited early: %v", err)
		default:
		}
		resp, err := http.Get(base + "/healthz")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("server did not become healthy within 10s")
}
