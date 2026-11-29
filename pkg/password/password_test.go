package password

import (
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	h, err := Hash("Correct-Horse-9")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=65536,t=3,p=2$") {
		t.Fatalf("unexpected format: %s", h)
	}
	if ok, err := Verify("Correct-Horse-9", h); err != nil || !ok {
		t.Fatalf("right password rejected: ok=%v err=%v", ok, err)
	}
	if ok, _ := Verify("correct-horse-9", h); ok {
		t.Fatal("wrong password accepted")
	}
}

func TestSamePasswordGetsDifferentHashes(t *testing.T) {
	a, _ := Hash("Same-Pass-1")
	b, _ := Hash("Same-Pass-1")
	if a == b {
		t.Fatal("salt is not random")
	}
}

func TestVerifyRejectsGarbage(t *testing.T) {
	if _, err := Verify("x", "not-a-hash"); err != ErrInvalidHash {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckStrength(t *testing.T) {
	cases := map[string]bool{ // password → acceptable
		"Short1!":        false,
		"alllowercase1!": false,
		"ALLUPPERCASE1!": false,
		"NoNumbers!!":    false,
		"NoSymbols123":   false,
		"Good-Pass1":     true,
		"Spaces Ok 1a":   true,
	}
	for pw, ok := range cases {
		msg := CheckStrength(pw)
		if (msg == "") != ok {
			t.Errorf("%q: got %q", pw, msg)
		}
	}
	if got := CheckStrength("abcdefgh"); got != "Add an uppercase letter, a number and a symbol" {
		t.Errorf("message = %q", got)
	}
}
