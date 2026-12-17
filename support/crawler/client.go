package crawler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"golang.org/x/net/html/charset"
	"golang.org/x/net/idna"

	"app/lang"
)

const MaxPageBytes = 2 << 20

type Page struct {
	URL  string
	HTML string
}

type Client struct{ http *httpclient.Client }

func NewClient() *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = dialPublic
	transport.MaxConnsPerHost = 2
	transport.ResponseHeaderTimeout = 15 * time.Second
	return &Client{http: httpclient.Transport(transport).Timeout(20*time.Second).
		Header("User-Agent", "SiteContentCollector/1.0").
		Header("Accept", "text/html,application/xhtml+xml").
		CheckRedirect(func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New(lang.Text("crawlers.redirect_limit"))
			}
			if len(via) == 0 {
				return nil
			}
			_, err := ResolveURL(via[0].URL.String(), req.URL.String())
			return err
		})}
}

func NormalizeURL(raw string) (string, error) {
	if len(raw) > 2000 || strings.ContainsAny(raw, "\x00\r\n") {
		return "", errors.New(lang.Text("crawlers.url_invalid"))
	}
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Opaque != "" || parsed.User != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return "", errors.New(lang.Text("crawlers.url_invalid"))
	}
	hostname := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if _, err := netip.ParseAddr(hostname); err != nil {
		hostname, err = idna.Lookup.ToASCII(hostname)
		if err != nil {
			return "", errors.New(lang.Text("crawlers.url_invalid"))
		}
	}
	if strings.Contains(hostname, "%") {
		return "", errors.New(lang.Text("crawlers.url_invalid"))
	}
	port := parsed.Port()
	if port != "" && !((parsed.Scheme == "http" && port == "80") || (parsed.Scheme == "https" && port == "443")) {
		return "", errors.New(lang.Text("crawlers.url_invalid"))
	}
	if ip, err := netip.ParseAddr(hostname); err == nil {
		if !publicIP(ip) {
			return "", errors.New(lang.Text("crawlers.address_blocked"))
		}
		hostname = ip.String()
		if ip.Is6() {
			hostname = "[" + hostname + "]"
		}
	} else {
		if !strings.Contains(hostname, ".") || strings.HasSuffix(hostname, ".localhost") || strings.HasSuffix(hostname, ".local") || strings.HasSuffix(hostname, ".internal") || strings.HasSuffix(hostname, ".test") {
			return "", errors.New(lang.Text("crawlers.address_blocked"))
		}
	}
	parsed.Host, parsed.Fragment, parsed.RawFragment = hostname, "", ""
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	return parsed.String(), nil
}

func ResolveURL(base, target string) (string, error) {
	normalized, err := NormalizeURL(base)
	if err != nil {
		return "", err
	}
	root, _ := url.Parse(normalized)
	ref, err := url.Parse(strings.TrimSpace(target))
	if err != nil {
		return "", errors.New(lang.Text("crawlers.url_invalid"))
	}
	resolved, err := NormalizeURL(root.ResolveReference(ref).String())
	if err != nil {
		return "", err
	}
	parsed, _ := url.Parse(resolved)
	if parsed.Scheme != root.Scheme || parsed.Host != root.Host {
		return "", errors.New(lang.Text("crawlers.origin_mismatch"))
	}
	return resolved, nil
}

var blockedNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("169.254.0.0/16"), netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("224.0.0.0/4"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, network := range blockedNetworks {
		if network.Contains(ip) {
			return false
		}
	}
	return true
}

func dialPublic(ctx context.Context, network, address string) (net.Conn, error) {
	hostname, port, err := net.SplitHostPort(address)
	if err != nil || (port != "80" && port != "443") {
		return nil, errors.New(lang.Text("crawlers.address_blocked"))
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", hostname)
	if err != nil || len(addresses) == 0 {
		return nil, errors.New(lang.Text("crawlers.resolve_failed"))
	}
	for _, ip := range addresses {
		if !publicIP(ip) {
			return nil, errors.New(lang.Text("crawlers.address_blocked"))
		}
	}
	dialer := net.Dialer{Timeout: 10 * time.Second}
	var last error
	for _, ip := range addresses {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		last = err
	}
	return nil, last
}

func (client *Client) Fetch(ctx context.Context, base, target string) (Page, error) {
	target, err := ResolveURL(base, target)
	if err != nil {
		return Page{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	response, err := client.http.Stream(ctx, http.MethodGet, target)
	if err != nil {
		return Page{}, errors.New(lang.Text("crawlers.fetch_failed"))
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Page{}, fmt.Errorf("%s (%d)", lang.Text("crawlers.http_status"), response.StatusCode)
	}
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || (mediaType != "text/html" && mediaType != "application/xhtml+xml") {
		return Page{}, errors.New(lang.Text("crawlers.not_html"))
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, MaxPageBytes+1))
	if err != nil || len(raw) > MaxPageBytes {
		return Page{}, errors.New(lang.Text("crawlers.page_too_large"))
	}
	decoded, err := charset.NewReader(bytes.NewReader(raw), response.Header.Get("Content-Type"))
	if err != nil {
		return Page{}, errors.New(lang.Text("crawlers.encoding_invalid"))
	}
	content, err := io.ReadAll(io.LimitReader(decoded, 3*MaxPageBytes+1))
	if err != nil || len(content) > 3*MaxPageBytes {
		return Page{}, errors.New(lang.Text("crawlers.page_too_large"))
	}
	final := target
	if response.Request != nil && response.Request.URL != nil {
		final, err = ResolveURL(base, response.Request.URL.String())
	}
	if err != nil {
		return Page{}, err
	}
	return Page{URL: final, HTML: string(content)}, nil
}
