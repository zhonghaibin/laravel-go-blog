package profiles

import "testing"

func TestProfileLinksOnlyAllowHTTPAndHTTPS(t *testing.T) {
	for _, value := range []string{"", "https://example.com/avatar.png", "http://example.com", " https://example.com/about "} {
		if !ValidURL(value) {
			t.Errorf("rejected %q", value)
		}
	}
	for _, value := range []string{"javascript:alert(1)", "data:text/html,<script>", "//example.com", "/avatar.png", "https://user:pass@example.com", "https://", "https://example.com/white space", "https://example.com/\npath"} {
		if ValidURL(value) {
			t.Errorf("accepted %q", value)
		}
	}
}
