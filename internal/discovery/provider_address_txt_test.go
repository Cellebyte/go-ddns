package discovery

import (
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type failingBody struct {
	io.Reader
	readErr, closeErr error
	closed            bool
}

func (b *failingBody) Read(p []byte) (int, error) {
	if b.readErr != nil {
		return 0, b.readErr
	}
	return b.Reader.Read(p)
}

func (b *failingBody) Close() error {
	b.closed = true
	return b.closeErr
}

func TestAddressTxtBodyErrors(t *testing.T) {
	readErr := errors.New("connection reset")
	closeErr := errors.New("close failed")
	for _, family := range []string{"IPv4", "IPv6"} {
		for _, failRead := range []bool{false, true} {
			t.Run(family+"/"+map[bool]string{false: "close", true: "read and close"}[failRead], func(t *testing.T) {
				addr := "192.0.2.1"
				if family == "IPv6" {
					addr = "2001:db8::1"
				}
				body := &failingBody{Reader: strings.NewReader(addr), closeErr: closeErr}
				if failRead {
					body.readErr = readErr
				}
				endpoint, _ := url.Parse("https://example.com/ip")
				httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: http.StatusOK, Body: body}, nil
				})}
				client := AddressTxtClient{endpoint: endpoint, v4HttpClient: httpClient, v6HttpClient: httpClient}
				query := client.IPv4
				if family == "IPv6" {
					query = client.IPv6
				}
				ip, err := query()
				if !errors.Is(err, closeErr) || (failRead && !errors.Is(err, readErr)) {
					t.Fatalf("expected body errors, got %v", err)
				}
				if !failRead && ip != netip.MustParseAddr(addr) {
					t.Fatalf("address = %v, want %s", ip, addr)
				}
				if !body.closed {
					t.Fatal("body not closed")
				}
			})
		}
	}
}
