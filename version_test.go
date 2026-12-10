package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func TestVersionGreater(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{{"v1.10.0", "v1.9.9", true}, {"v1.0.0", "1.0.0", false}, {"v0.9.9", "v1.0.0", false}, {"v2.0.0-beta", "v1.0.0", false}} {
		if got := versionGreater(tc.a, tc.b); got != tc.want {
			t.Fatalf("%s > %s = %v", tc.a, tc.b, got)
		}
	}
}
func TestCheckForUpdates(t *testing.T) {
	old := appVersion
	appVersion = "v1.0.0"
	defer func() { appVersion = old }()
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"tag_name":"v1.2.0","draft":false,"prerelease":false}`)), Header: make(http.Header)}, nil
	})}
	info, err := checkForUpdates(client, "https://example.test/releases/latest")
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.Latest != "v1.2.0" {
		t.Fatalf("unexpected update: %#v", info)
	}
}
