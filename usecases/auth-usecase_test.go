package usecases

import (
	"testing"
	"time"
)

func TestHumanDuration(t *testing.T) {
	cases := map[time.Duration]string{
		time.Hour:                      "1 hour",
		72 * time.Hour:                 "72 hours",
		15 * time.Minute:               "15 minutes",
		14*time.Minute + 2*time.Second: "15 minutes",
		time.Minute:                    "1 minute",
		30 * time.Second:               "30 seconds",
		0:                              "1 second",
	}
	for d, want := range cases {
		if got := humanDuration(d); got != want {
			t.Errorf("humanDuration(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestOptionalKeepsUTF8Valid(t *testing.T) {
	s := optional("ééé", 2)
	if s == nil || *s != "éé" {
		t.Fatalf("got %v", s)
	}
	if optional("", 5) != nil {
		t.Fatal("empty string should be nil")
	}
}
