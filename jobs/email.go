// Package jobs defines the background job types and their handlers (run by `worker`).
package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/pkg/mailer"
	"github.com/OshanDAS/collina-api/pkg/queue"
	"github.com/OshanDAS/collina-api/templates/email"
	"github.com/hibiken/asynq"
)

// TypeEmailSend renders an email template and sends it.
const TypeEmailSend = "email:send"

// EmailPayload is the job data. Data holds the template variables.
type EmailPayload struct {
	Template string                 `json:"template"`
	To       string                 `json:"to"`
	Data     map[string]interface{} `json:"data"`
}

// QueueEmail is what usecases call to send an email in the background.
func QueueEmail(ctx context.Context, template, to string, data map[string]interface{}) error {
	return queue.Enqueue(ctx, TypeEmailSend, EmailPayload{Template: template, To: to, Data: data})
}

// EmailHandler sends queued emails. A returned error makes asynq retry the job.
type EmailHandler struct {
	Sender mailer.Sender
}

// ProcessTask implements asynq.Handler.
func (h EmailHandler) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var p EmailPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		// A broken payload will never succeed, so don't retry it.
		return fmt.Errorf("email:send bad payload: %v: %w", err, asynq.SkipRetry)
	}
	rendered, err := email.Render(p.Template, p.Data)
	if err != nil {
		return fmt.Errorf("email:send render: %v: %w", err, asynq.SkipRetry)
	}
	if err := h.Sender.Send(ctx, mailer.Message{To: p.To, Subject: rendered.Subject, HTML: rendered.HTML, Text: rendered.Text}); err != nil {
		return err // retried with backoff
	}
	logger.Base().Info("Email sent", logger.SetString("template", p.Template), logger.SetString("to", p.To))
	return nil
}
