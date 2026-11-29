package common

import "testing"

func TestMaskEmail(t *testing.T) {
	cases := map[string]string{"jane@collina.lk": "j***@collina.lk", "a@b.co": "a***@b.co", "bad": "***"}
	for in, want := range cases {
		if got := MaskEmail(in); got != want {
			t.Errorf("MaskEmail(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsValidEmail(t *testing.T) {
	for _, ok := range []string{"jane@collina.lk", "j.p+tag@mail.example.com"} {
		if !IsValidEmail(ok) {
			t.Errorf("%q rejected", ok)
		}
	}
	for _, bad := range []string{"", "jane", "jane@", "@collina.lk", "Jane <jane@collina.lk>", "jane@localhost", "a b@c.lk"} {
		if IsValidEmail(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}
