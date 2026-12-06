package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mikey/faultline/internal/event"
)

func TestTestRunnerParseSample(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "testrunner_sample.log")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p := NewTestRunner("tests")
	var out []*event.Event
	for _, line := range strings.Split(string(data), "\n") {
		out = append(out, p.Feed(line)...)
	}
	out = append(out, p.Flush()...)
	if len(out) < 3 {
		t.Fatalf("got %d events, want at least 3: %+v", len(out), summaries(out))
	}
	foundJest, foundGo, foundPy := false, false, false
	for _, ev := range out {
		blob := ev.File + " " + ev.Message
		if strings.Contains(blob, "payments.test.js") || strings.Contains(blob, "FAIL src/payments") {
			foundJest = true
		}
		if strings.Contains(blob, "payments_test.go") || strings.Contains(blob, "TestCharge") {
			foundGo = true
		}
		if strings.Contains(blob, "test_payments.py") || strings.Contains(blob, "test_charge") || strings.Contains(blob, "expected id") {
			foundPy = true
		}
	}
	if !foundJest || !foundGo || !foundPy {
		t.Fatalf("missing runners jest=%v go=%v py=%v out=%+v", foundJest, foundGo, foundPy, summaries(out))
	}
}

func summaries(events []*event.Event) []string {
	out := make([]string, 0, len(events))
	for _, ev := range events {
		out = append(out, ev.Type+"|"+ev.Message+"|"+ev.File)
	}
	return out
}
