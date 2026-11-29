package email

import (
	"strings"
	"testing"
)

func TestRenderInvitation(t *testing.T) {
	r, err := Render(Invitation, map[string]interface{}{
		"Name": "Jane", "InvitedBy": "Nimal", "Role": "Editor",
		"Link": "http://localhost:5173/invite/abc", "ExpiresAt": "26 Nov 2026, 10:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Nimal has invited you", "<strong>Editor</strong>", "http://localhost:5173/invite/abc", "26 Nov 2026"} {
		if !strings.Contains(r.HTML, want) {
			t.Errorf("HTML missing %q", want)
		}
	}
	if !strings.Contains(r.Text, "Nimal has invited you") || strings.Contains(r.Text, "<") {
		t.Errorf("unexpected text body:\n%s", r.Text)
	}
}

func TestRenderEscapesHTML(t *testing.T) {
	r, err := Render(PasswordReset, map[string]interface{}{"Name": "<script>x</script>", "Link": "http://x", "ValidFor": "1 hour"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(r.HTML, "<script>") {
		t.Fatal("name was not escaped")
	}
}

func TestRenderUnknownTemplate(t *testing.T) {
	if _, err := Render("nope", nil); err == nil {
		t.Fatal("expected an error")
	}
}
