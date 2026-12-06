package main

import (
	"strings"
	"testing"

	"github.com/mikey/faultline/internal/event"
	"github.com/mikey/faultline/internal/redact"
)

func TestToSummaryDTOOmitsStackAndRaw(t *testing.T) {
	ev := event.Event{Type: "TypeError", Stack: "stack", Raw: "raw", Hash: "abc"}
	full := toDTO(ev, "", true)
	if full.Stack != "stack" || full.Raw != "raw" {
		t.Fatalf("toDTO dropped detail: %+v", full)
	}
	sum := toSummaryDTO(ev, true)
	if sum.Stack != "" || sum.Raw != "" {
		t.Fatalf("summary should omit stack/raw: %+v", sum)
	}
	if sum.Type != "TypeError" || sum.Hash != "abc" {
		t.Fatalf("summary dropped identity: %+v", sum)
	}
}

func TestToDTORedactsSecretsByDefault(t *testing.T) {
	ev := event.Event{
		Type:    "Error",
		Message: "API_KEY=supersecretvalue123 failed",
		Raw:     `Authorization: Bearer sk_live_abcdefghijklmnopqrstuv`,
		Hash:    "x",
	}
	d := toDTO(ev, "", false)
	if !d.Redacted {
		t.Fatal("expected redacted flag")
	}
	if strings.Contains(d.Message, "supersecretvalue123") || strings.Contains(d.Raw, "sk_live_") {
		t.Fatalf("secrets leaked: %+v", d)
	}
	if !strings.Contains(d.Message, redact.Placeholder) {
		t.Fatalf("expected placeholder in message: %q", d.Message)
	}
	raw := toDTO(ev, "", true)
	if raw.Redacted || !strings.Contains(raw.Raw, "sk_live_") {
		t.Fatalf("showRaw should keep secrets: %+v", raw)
	}
}
