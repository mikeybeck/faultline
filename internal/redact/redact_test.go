package redact

import "testing"

func TestStringRedactsCommonSecrets(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{
			`Authorization: Bearer sk_live_abcdefghijklmnopqrstuv`,
			`Authorization: Bearer [redacted]`,
		},
		{
			`API_KEY=supersecretvalue123`,
			`API_KEY=[redacted]`,
		},
		{
			`{"password":"hunter2","ok":true}`,
			`{"password":"[redacted]","ok":true}`,
		},
		{
			`https://api.example/?token=abc123&page=1`,
			`https://api.example/?token=[redacted]&page=1`,
		},
		{
			`ghp_abcdefghijklmnopqrstuvwxyz0123456789`,
			`[redacted]`,
		},
	}
	for _, tc := range cases {
		got := String(tc.in)
		if got != tc.want {
			t.Fatalf("String(%q)\n got %q\nwant %q", tc.in, got, tc.want)
		}
		if !HasSecret(tc.in) {
			t.Fatalf("HasSecret(%q) = false", tc.in)
		}
	}
}

func TestStringLeavesBenignText(t *testing.T) {
	in := `TypeError: Cannot read properties of undefined (reading 'id')`
	if got := String(in); got != in {
		t.Fatalf("unexpected redact: %q", got)
	}
}
