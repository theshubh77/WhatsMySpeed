//go:build windows

package speedtest

import (
	"net/http"
	"testing"
	"unsafe"
)

func TestWinHTTPStructLayouts(t *testing.T) {
	var ieCfg winhttpCurrentUserIEProxyConfig
	if got := unsafe.Sizeof(ieCfg); got != 32 {
		t.Fatalf("sizeof(WINHTTP_CURRENT_USER_IE_PROXY_CONFIG) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(ieCfg.AutoConfigUrl); got != 8 {
		t.Fatalf("offsetof(lpszAutoConfigUrl) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(ieCfg.Proxy); got != 16 {
		t.Fatalf("offsetof(lpszProxy) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(ieCfg.ProxyBypass); got != 24 {
		t.Fatalf("offsetof(lpszProxyBypass) = %d, want 24", got)
	}

	var autoOpts winhttpAutoProxyOptions
	if got := unsafe.Sizeof(autoOpts); got != 32 {
		t.Fatalf("sizeof(WINHTTP_AUTOPROXY_OPTIONS) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(autoOpts.AutoConfigUrl); got != 8 {
		t.Fatalf("offsetof(AutoConfigUrl) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(autoOpts.AutoLogonIfChallenged); got != 28 {
		t.Fatalf("offsetof(fAutoLogonIfChallenged) = %d, want 28", got)
	}

	var info winhttpProxyInfo
	if got := unsafe.Sizeof(info); got != 24 {
		t.Fatalf("sizeof(WINHTTP_PROXY_INFO) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(info.Proxy); got != 8 {
		t.Fatalf("offsetof(Proxy) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(info.ProxyBypass); got != 16 {
		t.Fatalf("offsetof(ProxyBypass) = %d, want 16", got)
	}

	if got := consumeHGlobalUTF16(nil); got != "" {
		t.Fatalf("expected empty string from nil HGLOBAL, got %q", got)
	}
}

func TestResolveProxyLiveWinHTTPNoPanic(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://speed.cloudflare.com/__down?bytes=0", nil)
	if err != nil {
		t.Fatal(err)
	}
	u, err := resolveProxy(req)
	if err != nil {
		t.Fatalf("unexpected error from live WinHTTP proxy lookup: %v", err)
	}
	t.Logf("Resolved live system proxy: %v", u)
}
