package mailer

import (
	"strings"
	"testing"
)

func TestBuildMIME(t *testing.T) {
	conf := Configuration{FromName: "Collina", FromAddress: "no-reply@collina.test", ReplyTo: "sales@collina.test"}
	raw, err := buildMIME(conf, Message{To: "jane@example.com", Subject: "You're invited — Collina", HTML: "<p>Hi</p>", Text: "Hi"})
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{
		`From: "Collina" <no-reply@collina.test>`,
		"To: jane@example.com",
		"Reply-To: sales@collina.test",
		"Subject: =?utf-8?q?",
		"multipart/alternative",
		"text/plain; charset=utf-8",
		"text/html; charset=utf-8",
		"<p>Hi</p>",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in:\n%s", want, s)
		}
	}
}

func TestValidate(t *testing.T) {
	ok := Configuration{Provider: "smtp", FromAddress: "a@b.c", SMTPHost: "localhost", SMTPPort: 1025}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := ok
	bad.Provider = "carrier-pigeon"
	if bad.Validate() == nil {
		t.Fatal("unknown provider accepted")
	}
}

func TestNewRequiresSender(t *testing.T) {
	conf := Configuration{Provider: "smtp", SMTPHost: "smtp-relay.brevo.com", SMTPPort: 587}
	if _, err := New(conf); err == nil {
		t.Fatal("missing from address accepted")
	}
	conf.FromAddress = "me@example.com"
	if _, err := New(conf); err != nil {
		t.Fatal(err)
	}
}
