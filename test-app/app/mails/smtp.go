package mails

import (
	"context"
	"net/smtp"

	"go.laravel.com/mail"
)

// SMTP delivers mail to a plain SMTP server, such as the mail catcher of a local or CI stack.
// The framework's own mailers are hosted providers; this transport keeps test mail on the machine.
type SMTP struct {
	Addr string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	var to []string
	for _, list := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, address := range list {
			to = append(to, address.Email)
		}
	}

	return smtp.SendMail(s.Addr, nil, email.From.Email, to, message)
}
