package stripe

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/stripe/stripe-cli/pkg/ansi"
)

// inspectHeaders is the default list of headers that will be printed.
var inspectHeaders = []string{
	"Authorization",
	"Content-Type",
	"Date",
	"Idempotency-Key",
	"Idempotency-Replayed",
	"Request-Id",
	"Stripe-Account",
	"Stripe-Context",
	"Stripe-Livemode",
	"Stripe-Version",
}

// DefaultPrintableHeaders returns the headers printed in verbose mode by default.
func DefaultPrintableHeaders() []string {
	return append([]string(nil), inspectHeaders...)
}

// downloadInspectHeaders is what gets printed for a file download rather than a
// Stripe API call: the headers that say what was served and by which hop, which
// is what tells a proxy or CDN problem apart from a bad release.
var downloadInspectHeaders = []string{
	"User-Agent",
	"Age",
	"Content-Length",
	"Content-Type",
	"Date",
	"ETag",
	"Last-Modified",
	"Location",
	"Request-Id",
	"Server",
	"Via",
	"X-Amz-Cf-Id",
	"X-Amz-Request-Id",
	"X-Cache",
}

type verboseRequestsKey struct{}

// WithVerboseRequests returns a context under which requests that have no flag
// of their own to consult print their request and response headers to stderr.
// Plugin management uses it: its requests are made several layers below the
// command that takes --verbose, including for dependencies installed along the
// way, and the context already reaches all of them.
func WithVerboseRequests(ctx context.Context) context.Context {
	return context.WithValue(ctx, verboseRequestsKey{}, true)
}

// VerboseRequests reports whether ctx was marked by WithVerboseRequests.
func VerboseRequests(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	verbose, _ := ctx.Value(verboseRequestsKey{}).(bool)
	return verbose
}

// NewVerboseDownloadTransport wraps transport so each request and response of a
// file download is printed to out, one pair per redirect hop. Download URLs are
// often pre-signed, so query strings are left out of everything it prints.
func NewVerboseDownloadTransport(transport http.RoundTripper, out io.Writer) http.RoundTripper {
	return &verboseTransport{
		Transport:        transport,
		Out:              out,
		PrintableHeaders: downloadInspectHeaders,
		RedactQuery:      true,
	}
}

type verboseTransport struct {
	Transport        http.RoundTripper
	Out              io.Writer
	PrintableHeaders []string

	// RedactQuery leaves the query string out of the request line and out of a
	// Location header, for URLs whose query carries a signature.
	RedactQuery bool
}

func (t *verboseTransport) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	t.dumpRequest(req)

	resp, err = t.Transport.RoundTrip(req)

	if err == nil {
		t.dumpResponse(resp)
	}

	return
}

func (t *verboseTransport) dumpRequest(req *http.Request) {
	requestURI := req.URL.RequestURI()
	if t.RedactQuery {
		requestURI = req.URL.EscapedPath()
	}
	info := fmt.Sprintf("> %s %s://%s%s", req.Method, req.URL.Scheme, req.URL.Host, requestURI)
	t.verbosePrintln(info)
	t.dumpHeaders(req.Header, ">")
}

func (t *verboseTransport) dumpResponse(resp *http.Response) {
	info := fmt.Sprintf("< HTTP %d", resp.StatusCode)
	t.verbosePrintln(info)
	t.dumpHeaders(resp.Header, "<")
}

func (t *verboseTransport) dumpHeaders(header http.Header, indent string) {
	for _, listed := range t.PrintableHeaders {
		for name, vv := range header {
			if !strings.EqualFold(name, listed) {
				continue
			}

			for _, v := range vv {
				if v != "" {
					r := regexp.MustCompile("(?i)^(basic|bearer) (.+)")
					if r.MatchString(v) {
						v = r.ReplaceAllString(v, "$1 [REDACTED]")
					}

					if t.RedactQuery && strings.EqualFold(name, "Location") {
						v = withoutQuery(v)
					}

					info := fmt.Sprintf("%s %s: %s", indent, name, v)
					t.verbosePrintln(info)
				}
			}
		}
	}
}

func (t *verboseTransport) verbosePrintln(msg string) {
	color := ansi.Color(t.Out)
	fmt.Fprintln(t.Out, color.Cyan(msg))
}

// withoutQuery returns rawURL with its query, fragment, and userinfo removed.
func withoutQuery(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "[REDACTED]"
	}
	u.User = nil
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	u.RawFragment = ""
	return u.String()
}
