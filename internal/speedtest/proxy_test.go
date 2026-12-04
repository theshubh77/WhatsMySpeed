package speedtest

import (
	"net/http"
	"testing"
)

func TestParseWindowsProxyForScheme(t *testing.T) {
	cases := []struct {
		name   string
		cfg    string
		scheme string
		want   string
	}{
		{name: "empty", cfg: "", scheme: "https", want: ""},
		{name: "direct", cfg: "DIRECT", scheme: "https", want: ""},
		{name: "single host port", cfg: "127.0.0.1:7890", scheme: "https", want: "http://127.0.0.1:7890"},
		{name: "scheme map selects https", cfg: "http=127.0.0.1:7890;https=127.0.0.1:7891", scheme: "https", want: "http://127.0.0.1:7891"},
		{name: "scheme map falls back to http for https", cfg: "http=127.0.0.1:7890", scheme: "https", want: "http://127.0.0.1:7890"},
		{name: "socks maps to socks5", cfg: "socks=127.0.0.1:10808", scheme: "https", want: "socks5://127.0.0.1:10808"},
		{name: "PAC PROXY failover", cfg: "DIRECT; PROXY 127.0.0.1:8080", scheme: "https", want: "http://127.0.0.1:8080"},
		{name: "PAC SOCKS5", cfg: "SOCKS5 127.0.0.1:1080; DIRECT", scheme: "https", want: "socks5://127.0.0.1:1080"},
	}

	for _, tc := range cases {
		got, err := parseWindowsProxyForScheme(tc.cfg, tc.scheme)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", tc.name, err)
		}
		gotStr := ""
		if got != nil {
			gotStr = got.String()
		}
		if gotStr != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.name, gotStr, tc.want)
		}
	}
}

func TestShouldBypassProxy(t *testing.T) {
	bypass := "<local>;*.corp.local;192.168.*;10.0.0.0/8;.example.internal"

	cases := []struct {
		host string
		want bool
	}{
		{"localhost", true},
		{"127.0.0.1", true},
		{"intranet", true},
		{"app.corp.local", true},
		{"192.168.1.50", true},
		{"10.4.0.9", true},
		{"svc.example.internal", true},
		{"bad.corp.local.evil.com", false},
		{"110.192.168.1", false},
		{"speed.cloudflare.com", false},
	}

	for _, tc := range cases {
		if got := shouldBypassProxy(tc.host, bypass); got != tc.want {
			t.Fatalf("shouldBypassProxy(%q) = %v, want %v", tc.host, got, tc.want)
		}
	}
}

func TestResolveProxyRespectsEnvAndLoopback(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:8888")
	t.Setenv("NO_PROXY", "")

	reqPub, err := http.NewRequest(http.MethodGet, "https://speed.cloudflare.com/__down?bytes=0", nil)
	if err != nil {
		t.Fatal(err)
	}
	u, err := resolveProxy(reqPub)
	if err != nil || u == nil || u.String() != "http://127.0.0.1:8888" {
		t.Fatalf("expected env HTTPS_PROXY to apply to public host, got u=%v err=%v", u, err)
	}

	reqLocal, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:12345/__down", nil)
	if err != nil {
		t.Fatal(err)
	}
	uLocal, err := resolveProxy(reqLocal)
	if err != nil || uLocal != nil {
		t.Fatalf("expected loopback host to bypass proxy, got u=%v err=%v", uLocal, err)
	}

	t.Setenv("NO_PROXY", "*.cloudflare.com")
	uBypassed, err := resolveProxy(reqPub)
	if err != nil || uBypassed != nil {
		t.Fatalf("expected NO_PROXY wildcard to bypass proxy, got u=%v err=%v", uBypassed, err)
	}
}
