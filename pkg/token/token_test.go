package token

import "testing"

func TestNew(t *testing.T) {
	raw, hash, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 43 || len(hash) != 64 {
		t.Fatalf("len(raw)=%d len(hash)=%d", len(raw), len(hash))
	}
	if Hash(raw) != hash {
		t.Fatal("hash does not match raw token")
	}
	if !LooksValid(raw) {
		t.Fatal("fresh token reported invalid")
	}
	raw2, _, _ := New()
	if raw == raw2 {
		t.Fatal("tokens are not random")
	}
}

func TestLooksValid(t *testing.T) {
	for _, bad := range []string{"", "short", "!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!", "a b"} {
		if LooksValid(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}
