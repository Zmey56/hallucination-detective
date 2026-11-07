package web_test

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/Zmey56/hallucination-detective/web"
)

// The page must not load anything from other sites: no CDN, no fonts, no
// analytics. A full URL in any web file is a sign that it does.
func TestWebHasNoExternalRequests(t *testing.T) {
	n := 0
	err := fs.WalkDir(web.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		n++
		b, err := fs.ReadFile(web.FS, path)
		if err != nil {
			return err
		}
		for _, bad := range []string{"http://", "https://"} {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s contains %q", path, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no web files are embedded")
	}
}
