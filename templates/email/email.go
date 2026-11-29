// Package email renders the transactional emails (FR-NOT-03) from the embedded templates.
// Each email has an HTML version (inside layout.html) and a plain-text version.
package email

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	texttemplate "text/template"
)

//go:embed *.html *.txt
var files embed.FS

// Template names. The worker receives one of these in the email:send job.
const (
	Invitation    = "invitation"
	PasswordReset = "password_reset"
)

var subjects = map[string]string{
	Invitation:    "You're invited to the Collina admin",
	PasswordReset: "Reset your Collina password",
}

var funcs = htmltemplate.FuncMap{
	"button": func(link, label string) map[string]string { return map[string]string{"Link": link, "Label": label} },
}

// Rendered is a ready-to-send email.
type Rendered struct {
	Subject string
	HTML    string
	Text    string
}

// Render builds the subject, HTML and text bodies for template name with data.
func Render(name string, data map[string]interface{}) (Rendered, error) {
	subject, ok := subjects[name]
	if !ok {
		return Rendered{}, fmt.Errorf("email: unknown template %q", name)
	}
	withSubject := map[string]interface{}{"Subject": subject}
	for k, v := range data {
		withSubject[k] = v
	}

	htmlTpl, err := htmltemplate.New("layout.html").Funcs(funcs).ParseFS(files, "layout.html", name+".html")
	if err != nil {
		return Rendered{}, fmt.Errorf("email: parse %s.html: %w", name, err)
	}
	var html bytes.Buffer
	if err := htmlTpl.ExecuteTemplate(&html, "layout", withSubject); err != nil {
		return Rendered{}, fmt.Errorf("email: render %s.html: %w", name, err)
	}

	textTpl, err := texttemplate.ParseFS(files, name+".txt")
	if err != nil {
		return Rendered{}, fmt.Errorf("email: parse %s.txt: %w", name, err)
	}
	var text bytes.Buffer
	if err := textTpl.Execute(&text, withSubject); err != nil {
		return Rendered{}, fmt.Errorf("email: render %s.txt: %w", name, err)
	}

	return Rendered{Subject: subject, HTML: html.String(), Text: text.String()}, nil
}
