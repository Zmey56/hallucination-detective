package detective

import (
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/Zmey56/hallucination-detective/cases"
)

// FuzzLoad feeds random bytes to Load as a case file. Load must never
// panic, and any case it accepts must be valid and load again after a
// JSON round trip.
func FuzzLoad(f *testing.F) {
	demo, err := cases.FS.ReadFile("lost-shell.json")
	if err != nil {
		f.Fatal(err)
	}
	valid, err := json.Marshal(validCase())
	if err != nil {
		f.Fatal(err)
	}
	f.Add(demo)
	f.Add(valid)
	f.Add(append(valid, " {}"...))
	f.Add([]byte(`{"id":"x","cheat":true}`))
	f.Add([]byte(`{"claims":[{"confidence":1e999}]}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`[]`))
	f.Add([]byte(``))

	f.Fuzz(func(t *testing.T, data []byte) {
		fsys := fstest.MapFS{"case.json": {Data: data}}
		c, err := Load(fsys, "case.json")
		if err != nil {
			return
		}
		if err := c.Validate(); err != nil {
			t.Fatalf("Load accepted a case that Validate rejects: %v", err)
		}
		again, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		fsys["case.json"] = &fstest.MapFile{Data: again}
		if _, err := Load(fsys, "case.json"); err != nil {
			t.Fatalf("accepted case does not load after a round trip: %v", err)
		}
	})
}
