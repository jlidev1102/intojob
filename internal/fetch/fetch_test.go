package fetch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func serve(t *testing.T, contentType, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// local returns a client that may reach the loopback test server.
func local() *Client { return newClient(true, 5*time.Second) }

func TestTextExtraction(t *testing.T) {
	srv := serve(t, "text/html; charset=utf-8", `<html><head><title>Go Dev - Acme</title>
<style>.x{color:red}</style><script>var secret = 1;</script></head>
<body><h1>Senior   Go
Developer</h1><p>Acme builds   things.</p><noscript>enable js</noscript>
<svg><text>icon</text></svg><ul><li>Go</li><li>SQL</li></ul></body></html>`)
	got, err := local().Text(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Go Dev - Acme", "Senior Go Developer", "Acme builds things.", "Go\nSQL"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, bad := range []string{"secret", "color:red", "enable js", "icon"} {
		if strings.Contains(got, bad) {
			t.Errorf("should have dropped %q in:\n%s", bad, got)
		}
	}
}

func TestPlainTextAllowed(t *testing.T) {
	srv := serve(t, "text/plain", "Hello posting")
	got, err := local().Text(context.Background(), srv.URL)
	if err != nil || got != "Hello posting" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestInvalidURLs(t *testing.T) {
	for _, u := range []string{"", "   ", "not a url", "ftp://example.com/x", "file:///etc/passwd", "http://", "//example.com", "javascript:alert(1)"} {
		if _, err := local().Text(context.Background(), u); !errors.Is(err, ErrInvalidURL) {
			t.Errorf("%q: got %v", u, err)
		}
	}
}

func TestProductionClientRefusesLoopback(t *testing.T) {
	srv := serve(t, "text/html", "<p>hi</p>")
	_, err := New().Text(context.Background(), srv.URL)
	if !errors.Is(err, ErrBlockedAddress) {
		t.Fatalf("got %v", err)
	}
}

func TestBlockedAddresses(t *testing.T) {
	blockedIPs := []string{"127.0.0.1", "::1", "10.0.0.1", "192.168.1.1", "172.16.0.1", "169.254.169.254",
		"0.0.0.0", "fc00::1", "fe80::1", "100.64.0.1", "::ffff:127.0.0.1", "224.0.0.1"}
	for _, s := range blockedIPs {
		if !blocked(netip.MustParseAddr(s)) {
			t.Errorf("%s should be blocked", s)
		}
	}
	for _, s := range []string{"8.8.8.8", "93.184.216.34", "2606:4700:4700::1111"} {
		if blocked(netip.MustParseAddr(s)) {
			t.Errorf("%s should be allowed", s)
		}
	}
}

func TestRedirectLimit(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srv.URL+"/again", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	if _, err := local().Text(context.Background(), srv.URL); err == nil || !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("got %v", err)
	}
}

func TestRedirectIsFollowed(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/final", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<p>landed</p>")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/final", http.StatusFound) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	got, err := local().Text(context.Background(), srv.URL)
	if err != nil || got != "landed" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestPageTooLarge(t *testing.T) {
	srv := serve(t, "text/html", "<p>"+strings.Repeat("a", maxBody+10)+"</p>")
	if _, err := local().Text(context.Background(), srv.URL); !errors.Is(err, ErrPageTooLarge) {
		t.Fatalf("got %v", err)
	}
}

func TestNotHTML(t *testing.T) {
	for _, ct := range []string{"application/pdf", "image/png", "application/json"} {
		srv := serve(t, ct, "data")
		if _, err := local().Text(context.Background(), srv.URL); !errors.Is(err, ErrNotHTML) {
			t.Errorf("%s: got %v", ct, err)
		}
	}
}

func TestBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	_, err := local().Text(context.Background(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("got %v", err)
	}
}

func TestNoReadableText(t *testing.T) {
	srv := serve(t, "text/html", "<html><body><script>x()</script><style>a{}</style></body></html>")
	if _, err := local().Text(context.Background(), srv.URL); !errors.Is(err, ErrNoText) {
		t.Fatalf("got %v", err)
	}
}

func TestTruncatesLongText(t *testing.T) {
	srv := serve(t, "text/html", "<p>"+strings.Repeat("é", maxText*2)+"</p>")
	got, err := local().Text(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(got)); n != maxText {
		t.Fatalf("got %d runes", n)
	}
}

func TestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	start := time.Now()
	_, err := newClient(true, 100*time.Millisecond).Text(context.Background(), srv.URL)
	if err == nil || time.Since(start) > time.Second {
		t.Fatalf("expected a quick timeout, got %v after %v", err, time.Since(start))
	}
}

func TestLatin1Decoded(t *testing.T) {
	srv := serve(t, "text/html; charset=iso-8859-1", "<p>caf\xe9</p>")
	got, err := local().Text(context.Background(), srv.URL)
	if err != nil || got != "café" {
		t.Fatalf("got %q, %v", got, err)
	}
}

const ashbyLike = `<!doctype html><html><head><title>Senior Software Engineer @ Miter</title>
<script type="application/ld+json">{
 "@context":"https://schema.org/","@type":"JobPosting","title":"Senior Software Engineer",
 "description":"<h2>About</h2><p>We build payroll.</p><h3>Our Tech Stack:</h3><ul><li>React</li><li>Node/Express</li><li>MongoDB</li></ul>",
 "hiringOrganization":{"@type":"Organization","name":"Miter"},
 "baseSalary":{"@type":"MonetaryAmount","currency":"USD","value":{"@type":"QuantitativeValue","minValue":190000,"maxValue":230000,"unitText":"YEAR"}}
}</script></head><body><div id="root"></div><script>window.x=1</script></body></html>`

func TestJobPostingJSONLDIsIncluded(t *testing.T) {
	srv := serve(t, "text/html", ashbyLike)
	got, err := local().Text(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Senior Software Engineer", "Employer: Miter", "190000", "230000", "USD", "YEAR",
		"We build payroll.", "Our Tech Stack:", "React\nNode/Express\nMongoDB"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "<li>") || strings.Contains(got, "window.x") || strings.Contains(got, "@context") {
		t.Errorf("markup or unrelated script leaked:\n%s", got)
	}
}

func TestJobPostingFoundInGraphAndArray(t *testing.T) {
	for name, ld := range map[string]string{
		"graph": `{"@graph":[{"@type":"Organization","name":"Other"},{"@type":"JobPosting","title":"Graph Job","description":"desc"}]}`,
		"array": `[{"@type":"WebSite"},{"@type":["Thing","JobPosting"],"title":"Graph Job","description":"desc"}]`,
	} {
		srv := serve(t, "text/html", `<html><body><p>visible</p><script type="application/ld+json">`+ld+`</script></body></html>`)
		got, err := local().Text(context.Background(), srv.URL)
		if err != nil || !strings.Contains(got, "Graph Job") || !strings.Contains(got, "visible") || strings.Contains(got, "Other") {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
}

func TestOtherOrBrokenJSONLDIgnored(t *testing.T) {
	for name, ld := range map[string]string{
		"organization": `{"@type":"Organization","name":"Acme Inc"}`,
		"broken":       `{"@type":"JobPosting", oops`,
	} {
		srv := serve(t, "text/html", `<html><body><p>visible</p><script type="application/ld+json">`+ld+`</script></body></html>`)
		got, err := local().Text(context.Background(), srv.URL)
		if err != nil || got != "visible" {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
}

func TestJSONLDOnlyPageHasText(t *testing.T) {
	srv := serve(t, "text/html", `<html><body><script type="application/ld+json">{"@type":"JobPosting","title":"Only Data"}</script></body></html>`)
	got, err := local().Text(context.Background(), srv.URL)
	if err != nil || !strings.Contains(got, "Only Data") {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestEscapedHTMLDescription(t *testing.T) {
	srv := serve(t, "text/html", `<html><body><script type="application/ld+json">{"@type":"JobPosting","title":"T","description":"&lt;p&gt;Escaped &amp;amp; fine&lt;/p&gt;&lt;ul&gt;&lt;li&gt;Go&lt;/li&gt;&lt;/ul&gt;"}</script></body></html>`)
	got, err := local().Text(context.Background(), srv.URL)
	if err != nil || strings.Contains(got, "<") || !strings.Contains(got, "Escaped & fine") || !strings.Contains(got, "Go") {
		t.Fatalf("got %q, %v", got, err)
	}
}
