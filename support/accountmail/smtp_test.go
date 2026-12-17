package accountmail

import (
	"bufio"
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"app/models"
	"go.laravel.com/mail"
)

func TestSMTPDeliversToAllEnvelopeRecipients(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	received := make(chan string, 1)
	failure := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			failure <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		reader := bufio.NewReader(conn)
		writer := bufio.NewWriter(conn)
		reply := func(value string) { _, _ = fmt.Fprint(writer, value+"\r\n"); _ = writer.Flush() }
		reply("220 local SMTP")
		recipients := 0
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				failure <- err
				return
			}
			line = strings.TrimSpace(line)
			switch {
			case strings.HasPrefix(line, "EHLO "):
				reply("250-localhost\r\n250 SIZE 100000")
			case line == "MAIL FROM:<sender@example.com>":
				reply("250 sender accepted")
			case strings.HasPrefix(line, "RCPT TO:"):
				recipients++
				reply("250 recipient accepted")
			case line == "DATA":
				if recipients != 3 {
					failure <- fmt.Errorf("received %d recipients", recipients)
					return
				}
				reply("354 send data")
				body, err := textproto.NewReader(reader).ReadDotBytes()
				if err != nil {
					failure <- err
					return
				}
				reply("250 queued")
				received <- string(body)
			case line == "QUIT":
				reply("221 goodbye")
				return
			default:
				failure <- fmt.Errorf("unexpected SMTP command %q", line)
				return
			}
		}
	}()
	address := listener.Addr().(*net.TCPAddr)
	settings := models.MailSetting{Enabled: true, Host: "127.0.0.1", Port: address.Port, Encryption: "none", FromAddress: "sender@example.com", FromName: "Site"}
	email := &mail.Email{ID: "test", Subject: "SMTP test", Text: "hello\n.secret\n", From: mail.Addr("old@example.com"), To: []mail.Address{mail.Addr("to@example.com")}, CC: []mail.Address{mail.Addr("cc@example.com")}, BCC: []mail.Address{mail.Addr("bcc@example.com")}}
	transport := Transport{Load: func(context.Context) (models.MailSetting, error) { return settings, nil }}
	if err := transport.Send(t.Context(), email); err != nil {
		t.Fatal(err)
	}
	if email.From.Email != "old@example.com" {
		t.Fatal("transport mutated the queued email")
	}
	select {
	case body := <-received:
		if !strings.Contains(body, "hello\n.secret") || !strings.Contains(body, "sender@example.com") || strings.Contains(body, "old@example.com") || strings.Contains(body, "bcc@example.com") {
			t.Fatalf("invalid body %q", body)
		}
	case err := <-failure:
		t.Fatal(err)
	case <-time.After(5 * time.Second):
		t.Fatal("SMTP server did not receive message")
	}
}

func TestSMTPRequiresSTARTTLSBeforeAuthentication(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	commands := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		reader := bufio.NewReader(conn)
		_, _ = fmt.Fprint(conn, "220 local SMTP\r\n")
		line, _ := reader.ReadString('\n')
		_, _ = fmt.Fprint(conn, "250-localhost\r\n250 AUTH PLAIN\r\n")
		rest, _ := reader.ReadString('\n')
		commands <- line + rest
	}()
	settings := models.MailSetting{Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, Encryption: "starttls", Username: "private"}
	err = deliver(t.Context(), settings, "secret", &mail.Email{}, nil)
	if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("expected STARTTLS rejection, got %v", err)
	}
	select {
	case seen := <-commands:
		if strings.Contains(seen, "AUTH") || strings.Contains(seen, "secret") {
			t.Fatal("credentials sent without encryption")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not close")
	}
}

func TestSMTPRespectsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := deliver(ctx, models.MailSetting{Host: "127.0.0.1", Port: 1}, "", &mail.Email{}, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled send: %v", err)
	}
}

func TestSMTPTransportSkipsConnectionWhenUnconfigured(t *testing.T) {
	called := false
	transport := Transport{Load: func(context.Context) (models.MailSetting, error) { called = true; return models.MailSetting{}, nil }}
	if err := transport.Send(t.Context(), &mail.Email{}); err == nil || !called {
		t.Fatal("disabled SMTP must not attempt delivery")
	}
}

func TestSMTPRejectsUntrustedTLSCertificates(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	defer server.Close()
	address := server.Listener.Addr().(*net.TCPAddr)
	err := deliver(t.Context(), models.MailSetting{Host: "127.0.0.1", Port: address.Port, Encryption: "tls", Username: "private"}, "secret", &mail.Email{}, nil)
	var untrusted x509.UnknownAuthorityError
	if !errors.As(err, &untrusted) {
		t.Fatalf("expected certificate verification failure, got %v", err)
	}
}

func TestSMTPCancellationInterruptsServerGreeting(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	closed := make(chan struct{})
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			close(closed)
			return
		}
		defer conn.Close()
		cancel()
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		_, _ = conn.Read(make([]byte, 1))
		close(closed)
	}()
	err = deliver(ctx, models.MailSetting{Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, Encryption: "none"}, "", &mail.Email{}, nil)
	if err == nil {
		t.Fatal("canceled SMTP connection succeeded")
	}
	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("canceled SMTP connection was left open")
	}
}
