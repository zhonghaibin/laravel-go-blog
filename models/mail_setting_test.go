package models

import (
	"context"
	"encoding/json/v2"
	"strings"
	"testing"
	"time"
)

func TestEmailVerificationPolicyPreservesActualStatus(t *testing.T) {
	pending := &User{}
	verified := &User{EmailVerifiedAt: new(time.Now())}
	for _, required := range []bool{true, false} {
		ctx := WithEmailVerification(context.Background(), required)
		if EmailAllowed(ctx, pending) == required {
			t.Fatal("pending account ignored the verification policy")
		}
		if !EmailAllowed(ctx, verified) || EmailAllowed(ctx, nil) {
			t.Fatal("invalid account access")
		}
		if pending.HasVerifiedEmail() {
			t.Fatal("optional verification must not verify the email")
		}
	}
	if EmailAllowed(context.Background(), pending) {
		t.Fatal("missing policy must fail closed")
	}
}

func TestMailSettingsDoNotExposePasswordAndRequireCompleteConfiguration(t *testing.T) {
	base := MailSetting{Enabled: true, Host: "smtp.example.com", Port: 587, Encryption: "starttls", Username: "sender", Password: "encrypted-secret", FromAddress: "sender@example.com"}
	if !base.Available() {
		t.Fatal("complete configuration rejected")
	}
	data, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "password") || strings.Contains(string(data), "encrypted-secret") {
		t.Fatal("password leaked in JSON")
	}
	for _, change := range []func(*MailSetting){
		func(m *MailSetting) { m.Enabled = false },
		func(m *MailSetting) { m.Host = "" },
		func(m *MailSetting) { m.Port = 0 },
		func(m *MailSetting) { m.Port = 65536 },
		func(m *MailSetting) { m.FromAddress = "" },
		func(m *MailSetting) { m.Password = "" },
		func(m *MailSetting) { m.Encryption = "invalid" },
		func(m *MailSetting) { m.Encryption = "none" },
	} {
		current := base
		change(&current)
		if current.Available() {
			t.Fatalf("incomplete mail settings considered available: %+v", current.ID)
		}
	}
	base.Username, base.Password, base.Encryption = "", "", "none"
	if !base.Available() {
		t.Fatal("anonymous SMTP relay rejected")
	}
}
