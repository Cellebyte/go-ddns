package doh

import (
	"errors"
	"io"
	"net/http"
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

func TestGetBodyErrors(t *testing.T) {
	readErr := errors.New("connection reset")
	closeErr := errors.New("close failed")
	for _, failRead := range []bool{false, true} {
		t.Run(map[bool]string{false: "close", true: "read and close"}[failRead], func(t *testing.T) {
			body := &failingBody{Reader: strings.NewReader("response"), closeErr: closeErr}
			if failRead {
				body.readErr = readErr
			}
			endpoint, _ := url.Parse("https://example.com/dns-query")
			client := Client{endpoint: endpoint, httpClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: body}, nil
			})}}
			_, err := client.get("query")
			if !errors.Is(err, closeErr) || (failRead && !errors.Is(err, readErr)) {
				t.Fatalf("expected body errors, got %v", err)
			}
			if !body.closed {
				t.Fatal("body not closed")
			}
		})
	}
}
