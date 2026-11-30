package browser

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const (
	defaultHTTPTimeout    = 15 * time.Second
	defaultMaxRedirects   = 5
	MaxSubresourceBytes   = 5 << 20  // 5 MiB per resource
	MaxTotalFetchBytes    = 20 << 20 // 20 MiB per fetch session
	maxInterstitialSample = 64 << 10
)

var cgnatPrefix = netip.MustParsePrefix("100.64.0.0/10")
var reservedV4Prefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
}

// IsAllowedIP verifies that ip resolves to a routable public unicast IP (after IPv4-in-IPv6 unmapping),
// rejecting loopback (unless allowLoopback is set), RFC 1918 / ULA private ranges, link-local / cloud metadata,
// CGNAT 100.64.0.0/10, multicast, unspecified, and reserved blocks.
func IsAllowedIP(ip netip.Addr, allowLoopback bool) bool {
	addr := ip.Unmap()
	if !addr.IsValid() {
		return false
	}
	if addr.IsLoopback() {
		return allowLoopback
	}
	if addr.IsUnspecified() || addr.IsMulticast() ||
		addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsInterfaceLocalMulticast() ||
		addr.IsPrivate() {
		return false
	}
	if cgnatPrefix.Contains(addr) {
		return false
	}
	if addr.Is4() {
		for _, pfx := range reservedV4Prefixes {
			if pfx.Contains(addr) {
				return false
			}
		}
	}
	return true
}

// ValidateURL parses and validates raw for safe external fetching.
func ValidateURL(raw string, allowLoopback bool) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("url is required")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("unsupported url scheme %q: only http and https are allowed", u.Scheme)
	}
	if u.User != nil {
		return nil, errors.New("urls with embedded credentials are not allowed")
	}
	host := strings.TrimSpace(u.Hostname())
	if host == "" {
		return nil, errors.New("url host is required")
	}
	lowerHost := strings.ToLower(strings.TrimSuffix(host, "."))
	if lowerHost == "metadata.google.internal" || lowerHost == "metadata.goog" || lowerHost == "instance-data" {
		return nil, fmt.Errorf("disallowed host %q", host)
	}
	if !allowLoopback && (lowerHost == "localhost" || strings.HasSuffix(lowerHost, ".localhost")) {
		return nil, fmt.Errorf("disallowed local host %q", host)
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if !IsAllowedIP(ip, allowLoopback) {
			return nil, fmt.Errorf("disallowed ip address %q", host)
		}
	}
	return u, nil
}

// SafeHTTPOpts configures the SSRF-hardened HTTP client.
type SafeHTTPOpts struct {
	AllowLoopback bool
	Timeout       time.Duration
	MaxRedirects  int
}

// NewSafeHTTPClient builds an http.Client whose net.Dialer.Control enforces IP allowlisting
// after DNS resolution and immediately before connect(), preventing DNS rebinding TOCTOU.
func NewSafeHTTPClient(opts SafeHTTPOpts) *http.Client {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}
	maxRedir := opts.MaxRedirects
	if maxRedir <= 0 {
		maxRedir = defaultMaxRedirects
	}

	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: -1,
		Control: func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil {
				return fmt.Errorf("ssrf guard blocked unparseable address %q: %w", address, err)
			}
			if !IsAllowedIP(ap.Addr(), opts.AllowLoopback) {
				return fmt.Errorf("ssrf guard blocked non-public ip %s", ap.Addr().Unmap())
			}
			return nil
		},
	}

	tr := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		DisableKeepAlives:     true,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
		MaxIdleConns:          1,
		ForceAttemptHTTP2:     true,
	}

	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedir {
				return fmt.Errorf("stopped after %d redirects", maxRedir)
			}
			if _, err := ValidateURL(req.URL.String(), opts.AllowLoopback); err != nil {
				return err
			}
			if len(via) > 0 && !sameOrigin(via[len(via)-1].URL, req.URL) {
				req.Header.Del("Authorization")
				req.Header.Del("Cookie")
			}
			return nil
		},
	}
}

func sameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

// SafeGet performs a single SSRF-guarded HTTP GET request up to maxBytes.
func SafeGet(ctx context.Context, client *http.Client, rawURL string, headers map[string]string, maxBytes int64, allowLoopback bool) (status int, hdr http.Header, body []byte, finalURL string, truncated bool, err error) {
	return SafeDo(ctx, client, http.MethodGet, rawURL, headers, maxBytes, allowLoopback)
}

// SafeDo performs a single SSRF-guarded HTTP request (GET or HEAD) up to maxBytes.
func SafeDo(ctx context.Context, client *http.Client, method, rawURL string, headers map[string]string, maxBytes int64, allowLoopback bool) (status int, hdr http.Header, body []byte, finalURL string, truncated bool, err error) {
	if _, err := ValidateURL(rawURL, allowLoopback); err != nil {
		return 0, nil, nil, "", false, err
	}
	if method == "" {
		method = http.MethodGet
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return 0, nil, nil, "", false, err
	}
	for k, v := range headers {
		kl := strings.ToLower(strings.TrimSpace(k))
		if kl == "host" || kl == "cookie" || kl == "authorization" || kl == "accept-encoding" {
			continue
		}
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36")
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, nil, "", false, err
	}
	defer resp.Body.Close()

	if strings.EqualFold(method, http.MethodHead) {
		return resp.StatusCode, resp.Header, nil, resp.Request.URL.String(), false, nil
	}
	data, trunc, readErr := ReadBounded(resp.Body, maxBytes)
	if readErr != nil {
		return resp.StatusCode, resp.Header, nil, resp.Request.URL.String(), trunc, readErr
	}
	return resp.StatusCode, resp.Header, data, resp.Request.URL.String(), trunc, nil
}

// ReadBounded reads at most maxBytes from r; truncated is true if more bytes were present.
func ReadBounded(r io.Reader, maxBytes int64) ([]byte, bool, error) {
	if maxBytes <= 0 {
		maxBytes = MaxSubresourceBytes
	}
	b, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(b)) > maxBytes {
		return b[:maxBytes], true, nil
	}
	return b, false, nil
}

// DetectInterstitial identifies Cloudflare/WAF/CAPTCHA/rate-limit challenge gates
// across HTTP response metadata and post-render DOM signals without false positives on prose.
func DetectInterstitial(status int, headers http.Header, title, bodyText, htmlSnippet string) (blocked bool, kind, reason string) {
	if headers != nil {
		if strings.EqualFold(strings.TrimSpace(headers.Get("cf-mitigated")), "challenge") {
			return true, "cloudflare_challenge", "site returned Cloudflare interactive challenge (cf-mitigated: challenge)"
		}
	}
	if status == http.StatusTooManyRequests {
		return true, "rate_limited", "site returned HTTP 429 Too Many Requests"
	}

	if len(htmlSnippet) > maxInterstitialSample {
		htmlSnippet = htmlSnippet[:maxInterstitialSample]
	}
	lowerHTML := strings.ToLower(htmlSnippet)
	lowerTitle := strings.ToLower(strings.TrimSpace(title))
	lowerBody := strings.ToLower(bodyText)

	hasCFMarker := strings.Contains(lowerHTML, "cf-chl-") ||
		strings.Contains(lowerHTML, "_cf_chl_opt") ||
		strings.Contains(lowerHTML, "cdn-cgi/challenge-platform")
	hasTurnstile := strings.Contains(lowerHTML, "challenges.cloudflare.com/turnstile") ||
		strings.Contains(lowerHTML, "cf-turnstile")
	hasCaptcha := strings.Contains(lowerHTML, "g-recaptcha") ||
		strings.Contains(lowerHTML, "hcaptcha.com/1/api.js") ||
		strings.Contains(lowerHTML, "data-hcaptcha-widget-id")

	if hasCFMarker {
		return true, "cloudflare_challenge", "detected Cloudflare challenge script/interstitial in rendered DOM"
	}
	if hasTurnstile && (lowerTitle == "just a moment..." || strings.Contains(lowerBody, "verify you are human")) {
		return true, "turnstile_challenge", "detected Turnstile verification gate blocking page content"
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		if hasTurnstile || hasCaptcha || strings.Contains(lowerBody, "access denied") || strings.Contains(lowerBody, "enable cookies") {
			return true, "waf_blocked", fmt.Sprintf("site returned HTTP %d access challenge/block", status)
		}
		return true, "auth_or_blocked", fmt.Sprintf("site returned HTTP %d (authentication required or bot protection)", status)
	}
	if hasCaptcha && len(strings.TrimSpace(bodyText)) < 400 {
		return true, "captcha_challenge", "page content gated behind CAPTCHA verification"
	}
	return false, "", ""
}
