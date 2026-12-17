package models

import (
	"context"
	"time"
)

type MailSetting struct {
	ID          int64     `json:"id"`
	Enabled     bool      `json:"enabled"`
	Host        string    `json:"host"`
	Port        int       `json:"port"`
	Encryption  string    `json:"encryption"`
	Username    string    `json:"username"`
	Password    string    `json:"-"`
	FromAddress string    `json:"from_address"`
	FromName    string    `json:"from_name"`
	Version     int64     `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (m MailSetting) Available() bool {
	return m.Enabled && m.Host != "" && m.Port > 0 && m.Port <= 65535 && m.FromAddress != "" &&
		(m.Encryption == "tls" || m.Encryption == "starttls" || (m.Encryption == "none" && m.Username == "")) &&
		(m.Username == "" || m.Password != "")
}

type verificationPolicyKey struct{}

func WithEmailVerification(ctx context.Context, required bool) context.Context {
	return context.WithValue(ctx, verificationPolicyKey{}, required)
}

func EmailVerificationRequired(ctx context.Context) bool {
	required, ok := ctx.Value(verificationPolicyKey{}).(bool)
	return !ok || required
}

func EmailAllowed(ctx context.Context, user *User) bool {
	return user != nil && (!EmailVerificationRequired(ctx) || user.HasVerifiedEmail())
}
