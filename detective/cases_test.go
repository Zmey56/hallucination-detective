package detective_test

import (
	"testing"

	"github.com/Zmey56/hallucination-detective/cases"
	"github.com/Zmey56/hallucination-detective/detective"
)

func TestEmbeddedCasesLoad(t *testing.T) {
	all, err := detective.LoadAll(cases.FS)
	if err != nil {
		t.Fatalf("LoadAll() = %v", err)
	}
	if len(all) == 0 {
		t.Fatal("LoadAll() found no cases")
	}
}
