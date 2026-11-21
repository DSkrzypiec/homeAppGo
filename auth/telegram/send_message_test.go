package telegram

import (
	"net/url"
	"strings"
	"testing"
)

func TestSendMessageUrlEncodesText(t *testing.T) {
	c := NewClient(nil, "123:abc", "-1001234567890")
	texts := []string{
		"[Info] [user] Uploaded new document [faktura][pdf] of size 0.12 MB",
		"Uploaded new counters state for [2026-11-21]: Water{Cold: 10 liters, Hot: 5 liters}, Energy 12.50 kWh.",
		"line one\nline two & more #tag 100% żółć",
	}

	for _, text := range texts {
		raw := c.sendMessageUrl(text)
		if strings.ContainsAny(raw, " \n") {
			t.Errorf("URL contains raw whitespace: %q", raw)
		}
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatalf("cannot parse URL %q: %v", raw, err)
		}
		q := u.Query()
		if got := q.Get("text"); got != text {
			t.Errorf("decoded text = %q, want %q", got, text)
		}
		if got := q.Get("chat_id"); got != "-1001234567890" {
			t.Errorf("chat_id = %q, want -1001234567890", got)
		}
	}
}
