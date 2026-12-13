// Package fetch downloads a web page and reduces it to readable text.
package fetch

import (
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
	"syscall"
	"time"

	"golang.org/x/net/html/charset"
)

const (
	maxBody      = 2 << 20 // 2 MB of response body
	maxText      = 60000   // characters sent on to the model
	maxRedirects = 5
	timeout      = 15 * time.Second
	userAgent    = "Mozilla/5.0 (compatible; injob/1.0)"
)

var (
	ErrInvalidURL     = errors.New("enter a valid http or https URL")
	ErrBlockedAddress = errors.New("that address is not allowed (local and private network addresses are blocked)")
	ErrPageTooLarge   = errors.New("page is too large to import")
	ErrNotHTML        = errors.New("that URL is not a web page (expected HTML or text)")
	ErrNoText         = errors.New("no readable text on this page")
)

// Fetcher turns a URL into the page's readable text.
type Fetcher interface {
	Text(ctx context.Context, rawURL string) (string, error)
}

// Client downloads pages. Build one with New.
type Client struct{ http *http.Client }

// New returns a Client that refuses loopback, private and link-local addresses.
func New() *Client { return newClient(false, timeout) }

// newClient is also used by tests, which need to reach a loopback server.
func newClient(allowPrivate bool, timeout time.Duration) *Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	if !allowPrivate {
		// Control runs for every connection attempt with the already-resolved IP,
		// so it also covers redirects and DNS tricks, not just the typed URL.
		dialer.Control = func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return ErrBlockedAddress
			}
			ip, err := netip.ParseAddr(host)
			if err != nil || blocked(ip) {
				return ErrBlockedAddress
			}
			return nil
		}
	}
	return &Client{http: &http.Client{
		Timeout: timeout,
		// No proxy: a proxy would receive the dial instead of the real host and
		// bypass the address check above.
		Transport: &http.Transport{DialContext: dialer.DialContext, Proxy: nil},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errors.New("too many redirects")
			}
			return nil
		},
	}}
}

// cgnat is the carrier-grade NAT range, which IsPrivate does not cover.
var cgnat = netip.MustParsePrefix("100.64.0.0/10")

func blocked(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() || cgnat.Contains(ip)
}

// Text downloads rawURL and returns its readable text.
func (c *Client) Text(ctx context.Context, rawURL string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", ErrInvalidURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", ErrInvalidURL
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9")

	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, ErrBlockedAddress) {
			return "", ErrBlockedAddress
		}
		if errors.Is(err, context.DeadlineExceeded) || isTimeout(err) {
			return "", errors.New("the page took too long to respond")
		}
		return "", fmt.Errorf("could not download the page: %w", unwrapURLError(err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the page returned HTTP %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct != "" {
		mt, _, err := mime.ParseMediaType(ct)
		if err != nil || (mt != "text/html" && mt != "application/xhtml+xml" && mt != "text/plain") {
			return "", ErrNotHTML
		}
	}
	// charset converts to UTF-8 using the header, then any <meta> tag.
	r, err := charset.NewReader(io.LimitReader(resp.Body, maxBody+1), ct)
	if err != nil {
		return "", fmt.Errorf("could not read the page: %w", err)
	}
	body, err := io.ReadAll(r)
	if err != nil {
		if isTimeout(err) || errors.Is(err, context.DeadlineExceeded) {
			return "", errors.New("the page took too long to respond")
		}
		return "", fmt.Errorf("could not read the page: %w", err)
	}
	if len(body) > maxBody {
		return "", ErrPageTooLarge
	}

	text := toText(string(body), ct)
	if text == "" {
		return "", ErrNoText
	}
	if r := []rune(text); len(r) > maxText {
		text = string(r[:maxText])
	}
	return text, nil
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func unwrapURLError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
