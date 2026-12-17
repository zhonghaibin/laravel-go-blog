package legacy

import "testing"

func TestNavigationLinksPreserveStoredValuesAndExternalURLs(t *testing.T) {
	for _, test := range []struct{ raw, want string }{
		{"/blog/posts/42?category=a%26b#comments", "/posts/42?category=a%26b#comments"},
		{"/blog?search=test", "/?search=test"},
		{"https://other.example/blog/posts/42", "https://other.example/blog/posts/42"},
		{"//other.example/blog/posts", "//other.example/blog/posts"},
		{"/blogger/posts", "/blogger/posts"},
		{"/posts/42", "/posts/42"},
		{"/blog//other.example/posts", "/other.example/posts"},
	} {
		if got := NavigationURL(test.raw); got != test.want {
			t.Errorf("%q: got %q, want %q", test.raw, got, test.want)
		}
	}
}
