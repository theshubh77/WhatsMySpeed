//go:build windows

package speedtest

import (
	"net/url"
	"unsafe"

	"github.com/WhatsMySpeed/WhatsMySpeed/internal/config"
	"golang.org/x/sys/windows"
)

const (
	winhttpAccessTypeNamedProxy uint32 = 3
	winhttpAutoProxyConfigURL   uint32 = 0x00000002
)

var (
	modWinHTTP                                = windows.NewLazySystemDLL("winhttp.dll")
	procWinHttpGetIEProxyConfigForCurrentUser = modWinHTTP.NewProc("WinHttpGetIEProxyConfigForCurrentUser")
	procWinHttpOpen                           = modWinHTTP.NewProc("WinHttpOpen")
	procWinHttpGetProxyForUrl                 = modWinHTTP.NewProc("WinHttpGetProxyForUrl")
	procWinHttpCloseHandle                    = modWinHTTP.NewProc("WinHttpCloseHandle")

	modKernel32    = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalFree = modKernel32.NewProc("GlobalFree")
)

type winhttpCurrentUserIEProxyConfig struct {
	AutoDetect    int32
	_             uint32
	AutoConfigUrl *uint16
	Proxy         *uint16
	ProxyBypass   *uint16
}

type winhttpAutoProxyOptions struct {
	Flags                 uint32
	AutoDetectFlags       uint32
	AutoConfigUrl         *uint16
	Reserved              uintptr
	ReservedSize          uint32
	AutoLogonIfChallenged int32
}

type winhttpProxyInfo struct {
	AccessType  uint32
	_           uint32
	Proxy       *uint16
	ProxyBypass *uint16
}

func consumeHGlobalUTF16(ptr *uint16) string {
	if ptr == nil {
		return ""
	}
	defer procGlobalFree.Call(uintptr(unsafe.Pointer(ptr)))
	return windows.UTF16PtrToString(ptr)
}

func resolveOSProxy(target *url.URL) (*url.URL, error) {
	if target == nil {
		return nil, nil
	}

	var ieCfg winhttpCurrentUserIEProxyConfig
	ok, _, _ := procWinHttpGetIEProxyConfigForCurrentUser.Call(uintptr(unsafe.Pointer(&ieCfg)))
	if ok == 0 {
		return nil, nil
	}

	autoConfigURL := consumeHGlobalUTF16(ieCfg.AutoConfigUrl)
	proxyStr := consumeHGlobalUTF16(ieCfg.Proxy)
	bypassStr := consumeHGlobalUTF16(ieCfg.ProxyBypass)

	host := target.Hostname()
	if proxyStr != "" {
		if shouldBypassProxy(host, bypassStr) {
			return nil, nil
		}
		return parseWindowsProxyForScheme(proxyStr, target.Scheme)
	}

	// Only resolve explicit PAC URLs here so networks without WPAD never stall for seconds.
	if autoConfigURL != "" {
		pacProxy, pacBypass, pacOK := resolvePACProxy(target.String(), autoConfigURL)
		if pacOK {
			if shouldBypassProxy(host, pacBypass) {
				return nil, nil
			}
			return parseWindowsProxyForScheme(pacProxy, target.Scheme)
		}
	}

	return nil, nil
}

func resolvePACProxy(targetURL, pacURL string) (proxyStr, bypassStr string, ok bool) {
	uaPtr, err := windows.UTF16PtrFromString("WhatsMySpeed/" + config.AppVersion)
	if err != nil {
		return "", "", false
	}
	hSession, _, _ := procWinHttpOpen.Call(
		uintptr(unsafe.Pointer(uaPtr)),
		0, // WINHTTP_ACCESS_TYPE_DEFAULT_PROXY
		0,
		0,
		0,
	)
	if hSession == 0 {
		return "", "", false
	}
	defer procWinHttpCloseHandle.Call(hSession)

	targetPtr, err := windows.UTF16PtrFromString(targetURL)
	if err != nil {
		return "", "", false
	}
	pacPtr, err := windows.UTF16PtrFromString(pacURL)
	if err != nil {
		return "", "", false
	}

	autoOpts := winhttpAutoProxyOptions{
		Flags:                 winhttpAutoProxyConfigURL,
		AutoConfigUrl:         pacPtr,
		AutoLogonIfChallenged: 1,
	}
	var info winhttpProxyInfo
	ret, _, _ := procWinHttpGetProxyForUrl.Call(
		hSession,
		uintptr(unsafe.Pointer(targetPtr)),
		uintptr(unsafe.Pointer(&autoOpts)),
		uintptr(unsafe.Pointer(&info)),
	)
	if ret == 0 {
		return "", "", false
	}

	pStr := consumeHGlobalUTF16(info.Proxy)
	bStr := consumeHGlobalUTF16(info.ProxyBypass)
	if info.AccessType != winhttpAccessTypeNamedProxy || pStr == "" {
		return "", "", false
	}
	return pStr, bStr, true
}
