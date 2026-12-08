package mail

import (
	"strings"
	"testing"
	"time"
)

func TestFormat(t *testing.T) {
	t.Parallel()
	b, err := Format("Quickstack <noreply@example.com>", Message{
		To: "ana@example.com", Subject: "Réinitialiser", Text: "line one\nline two",
	}, time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		"From: \"Quickstack\" <noreply@example.com>\r\n",
		"To: ana@example.com\r\n",
		"Subject: =?utf-8?q?R=C3=A9initialiser?=\r\n",
		"@example.com>\r\n",
		"\r\n\r\nline one\r\nline two",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("message lacks %q:\n%s", want, s)
		}
	}
	if _, err := Format("noreply@example.com", Message{To: "a@b.c\r\nBcc: x@y.z"}, time.Now()); err == nil {
		t.Error("Format accepted a newline in To")
	}
}
