package mailer

import (
	"context"
	"errors"
	"log"
	"strings"
)

type Mailer struct {
	Sender string
}

func New(sender string) *Mailer {
	return &Mailer{Sender: sender}
}

func (m *Mailer) Send(_ context.Context, to, subject, body string) error {
	if strings.Contains(strings.ToLower(to), "fail") {
		return errors.New("simulated email provider failure")
	}

	log.Printf("email sent: from=%s to=%s subject=%q body=%q", m.Sender, to, subject, body)
	return nil
}