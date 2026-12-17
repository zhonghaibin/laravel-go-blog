package accountmail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"time"

	"app/models"
	"go.laravel.com/crypt"
	"go.laravel.com/mail"
)

type Transport struct {
	Load func(context.Context) (models.MailSetting, error)
}

func (t Transport) Send(ctx context.Context, email *mail.Email) error {
	settings, err := t.Load(ctx)
	if err != nil {
		return err
	}
	if !settings.Available() {
		return errors.New("accountmail: SMTP is not configured or is disabled")
	}
	password := ""
	if settings.Username != "" {
		password, err = crypt.DecryptString(ctx, settings.Password)
		if err != nil {
			return errors.New("accountmail: cannot decrypt SMTP credentials")
		}
	}
	copy := *email
	copy.From = mail.Address{Email: settings.FromAddress, Name: settings.FromName}
	raw, err := copy.MIME(ctx)
	if err != nil {
		return err
	}
	return deliver(ctx, settings, password, &copy, raw)
}

func deliver(ctx context.Context, settings models.MailSetting, password string, email *mail.Email, raw []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	endpoint := net.JoinHostPort(settings.Host, strconv.Itoa(settings.Port))
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", endpoint)
	if err != nil {
		return fmt.Errorf("accountmail: connect: %w", err)
	}
	defer conn.Close()
	rawConn := conn
	stop := context.AfterFunc(ctx, func() { _ = rawConn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	tlsConfig := &tls.Config{ServerName: settings.Host, MinVersion: tls.VersionTLS12}
	if settings.Encryption == "tls" {
		secure := tls.Client(conn, tlsConfig)
		if err := secure.HandshakeContext(ctx); err != nil {
			return fmt.Errorf("accountmail: TLS: %w", err)
		}
		conn = secure
	}
	client, err := smtp.NewClient(conn, settings.Host)
	if err != nil {
		return fmt.Errorf("accountmail: greeting: %w", err)
	}
	defer client.Close()
	if settings.Encryption == "starttls" {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return errors.New("accountmail: server does not support STARTTLS")
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("accountmail: STARTTLS: %w", err)
		}
	}
	if settings.Username != "" {
		if _, ok := client.TLSConnectionState(); !ok {
			return errors.New("accountmail: refusing SMTP authentication without TLS")
		}
		if err := client.Auth(smtp.PlainAuth("", settings.Username, password, settings.Host)); err != nil {
			return fmt.Errorf("accountmail: authentication: %w", err)
		}
	}
	if err := client.Mail(email.From.Email); err != nil {
		return fmt.Errorf("accountmail: sender: %w", err)
	}
	for _, recipients := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, recipient := range recipients {
			if err := client.Rcpt(recipient.Email); err != nil {
				return fmt.Errorf("accountmail: recipient: %w", err)
			}
		}
	}
	body, err := client.Data()
	if err != nil {
		return fmt.Errorf("accountmail: DATA: %w", err)
	}
	if _, err := body.Write(raw); err != nil {
		_ = body.Close()
		return err
	}
	if err := body.Close(); err != nil {
		return fmt.Errorf("accountmail: delivery: %w", err)
	}
	// DATA acceptance confirms delivery; a failed QUIT must not cause duplicate retries.
	_ = client.Quit()
	return nil
}
