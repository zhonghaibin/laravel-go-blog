package mailsettings

import (
	"strings"
	"testing"
)

func TestSMTPHostValidation(t *testing.T) {
	for _, host := range []string{"smtp.example.com", "localhost", "127.0.0.1", "::1", "mail-server.example.com", "smtp.example.com."} {
		if !ValidHost(host) {
			t.Errorf("rejected %q", host)
		}
	}
	for _, host := range []string{"", "https://smtp.example.com", "smtp.example.com:587", "mail/path", "smtp\r\nAUTH", "smtp example.com", "-mail.example", "mail-.example", "mail..example", strings.Repeat("a", 64) + ".com", "[::1]", "邮件.example"} {
		if ValidHost(host) {
			t.Errorf("accepted %q", host)
		}
	}
}
