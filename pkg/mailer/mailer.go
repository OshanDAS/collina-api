// Package mailer sends email through SMTP (the Brevo relay, in every environment) or, as an
// alternative, the Resend HTTP API. Only the background worker sends mail; the API queues jobs.
package mailer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

// Configuration is loaded from config/mail.yaml. Secrets come from env only.
type Configuration struct {
	Provider    string `yaml:"provider" env:"COLLINA_MAIL_PROVIDER"` // smtp | resend
	FromName    string `yaml:"from_name" env:"COLLINA_MAIL_FROM_NAME"`
	FromAddress string `yaml:"from_address" env:"COLLINA_MAIL_FROM_ADDRESS"`
	ReplyTo     string `yaml:"reply_to" env:"COLLINA_MAIL_REPLY_TO"`

	SMTPHost     string `yaml:"smtp_host" env:"COLLINA_SMTP_HOST"`
	SMTPPort     int    `yaml:"smtp_port" env:"COLLINA_SMTP_PORT"`
	SMTPUser     string `yaml:"smtp_user" env:"COLLINA_SMTP_USER"`
	SMTPPassword string `yaml:"-" env:"COLLINA_SMTP_PASSWORD"`

	ResendAPIKey string `yaml:"-" env:"COLLINA_RESEND_API_KEY"`
}

// Validate checks the settings for the chosen provider.
// The sender and credentials are checked by New, when the worker starts: the API only queues
// emails, so it must start even before mail is set up.
func (c *Configuration) Validate() error {
	switch c.Provider {
	case "smtp":
		if c.SMTPHost == "" || c.SMTPPort == 0 {
			return errors.New("smtp_host and smtp_port are required for provider smtp")
		}
	case "resend":
		// The key is checked when the worker starts (the API never sends mail itself).
	default:
		return fmt.Errorf("provider must be smtp or resend (got %q)", c.Provider)
	}
	return nil
}

// Message is one email with HTML and plain-text bodies.
type Message struct {
	To      string
	Subject string
	HTML    string
	Text    string
}

// Sender delivers a message.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// New returns the sender for the configured provider.
func New(conf Configuration) (Sender, error) {
	if conf.FromAddress == "" {
		return nil, errors.New("mailer: COLLINA_MAIL_FROM_ADDRESS is required (a sender verified with your mail provider)")
	}
	switch conf.Provider {
	case "smtp":
		return &smtpSender{conf: conf}, nil
	case "resend":
		if conf.ResendAPIKey == "" {
			return nil, errors.New("mailer: COLLINA_RESEND_API_KEY is required for provider resend")
		}
		return &resendSender{conf: conf, client: &http.Client{Timeout: 15 * time.Second}}, nil
	default:
		return nil, fmt.Errorf("mailer: unknown provider %q", conf.Provider)
	}
}

func from(conf Configuration) string {
	return (&mail.Address{Name: conf.FromName, Address: conf.FromAddress}).String()
}

// --- SMTP ---------------------------------------------------------------------------------

type smtpSender struct {
	conf Configuration
}

// smtpTimeout bounds one whole SMTP conversation, so a slow or unreachable server can't hang
// the worker (net/smtp.SendMail has no timeout of its own).
const smtpTimeout = 30 * time.Second

func (s *smtpSender) Send(ctx context.Context, msg Message) error {
	raw, err := buildMIME(s.conf, msg)
	if err != nil {
		return err
	}
	addr := net.JoinHostPort(s.conf.SMTPHost, strconv.Itoa(s.conf.SMTPPort))
	if err := s.send(ctx, addr, msg.To, raw); err != nil {
		return fmt.Errorf("mailer: smtp send to %s: %w", addr, err)
	}
	return nil
}

// send does what smtp.SendMail does, plus a deadline and a rule: credentials are only ever sent
// over TLS (STARTTLS), except to a server on this machine.
func (s *smtpSender) send(ctx context.Context, addr, to string, raw []byte) error {
	ctx, cancel := context.WithTimeout(ctx, smtpTimeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)

	c, err := smtp.NewClient(conn, s.conf.SMTPHost)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()

	local := s.conf.SMTPHost == "localhost" || s.conf.SMTPHost == "127.0.0.1" || s.conf.SMTPHost == "::1"
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: s.conf.SMTPHost, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	} else if !local {
		return errors.New("server does not offer STARTTLS; refusing to send credentials in clear text")
	}
	if s.conf.SMTPUser != "" {
		if err := c.Auth(smtp.PlainAuth("", s.conf.SMTPUser, s.conf.SMTPPassword, s.conf.SMTPHost)); err != nil {
			return err
		}
	}
	if err := c.Mail(s.conf.FromAddress); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(raw); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// buildMIME writes a multipart/alternative message (plain text first, HTML second).
func buildMIME(conf Configuration, msg Message) ([]byte, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)

	var head bytes.Buffer
	head.WriteString("From: " + from(conf) + "\r\n")
	head.WriteString("To: " + msg.To + "\r\n")
	if conf.ReplyTo != "" {
		head.WriteString("Reply-To: " + conf.ReplyTo + "\r\n")
	}
	head.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", msg.Subject) + "\r\n")
	head.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	head.WriteString("Message-ID: " + messageID(conf.FromAddress) + "\r\n")
	head.WriteString("MIME-Version: 1.0\r\n")
	head.WriteString("Content-Type: multipart/alternative; boundary=" + mw.Boundary() + "\r\n\r\n")

	for _, part := range []struct{ ctype, content string }{
		{"text/plain; charset=utf-8", msg.Text},
		{"text/html; charset=utf-8", msg.HTML},
	} {
		w, err := mw.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {part.ctype},
			"Content-Transfer-Encoding": {"8bit"},
		})
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(w, part.content); err != nil {
			return nil, err
		}
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	return append(head.Bytes(), body.Bytes()...), nil
}

func messageID(fromAddress string) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	domain := "collina.local"
	if at := strings.LastIndex(fromAddress, "@"); at >= 0 {
		domain = fromAddress[at+1:]
	}
	return "<" + hex.EncodeToString(b) + "@" + domain + ">"
}

// --- Resend -------------------------------------------------------------------------------

const resendEndpoint = "https://api.resend.com/emails"

type resendSender struct {
	conf   Configuration
	client *http.Client
}

func (s *resendSender) Send(ctx context.Context, msg Message) error {
	payload := map[string]interface{}{
		"from":    from(s.conf),
		"to":      []string{msg.To},
		"subject": msg.Subject,
		"html":    msg.HTML,
		"text":    msg.Text,
	}
	if s.conf.ReplyTo != "" {
		payload["reply_to"] = s.conf.ReplyTo
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, resendEndpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.conf.ResendAPIKey)
	req.Header.Set("Content-Type", "application/json")

	res, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("mailer: resend request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("mailer: resend returned %d: %s", res.StatusCode, strings.TrimSpace(string(detail)))
	}
	return nil
}
