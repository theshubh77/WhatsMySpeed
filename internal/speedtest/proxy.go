package speedtest

import (
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

type cachedProxyEntry struct {
	proxyURL  *url.URL
	expiresAt time.Time
}

var (
	osProxyMu    sync.Mutex
	osProxyCache = make(map[string]cachedProxyEntry)
)

const osProxyCacheTTL = 5 * time.Second

func resolveProxy(req *http.Request) (*url.URL, error) {
	if req == nil || req.URL == nil {
		return nil, nil
	}

	host := req.URL.Hostname()
	if isLoopbackHost(host) {
		return nil, nil
	}

	// Explicit environment proxies (HTTP_PROXY / HTTPS_PROXY / ALL_PROXY / NO_PROXY) win first.
	if u, err := resolveEnvProxy(req.URL); err != nil || u != nil {
		return u, err
	}

	return resolveOSProxyCached(req.URL)
}

func firstNonEmptyEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func resolveEnvProxy(target *url.URL) (*url.URL, error) {
	if target == nil {
		return nil, nil
	}
	noProxy := firstNonEmptyEnv("NO_PROXY", "no_proxy")
	if noProxy != "" && shouldBypassProxy(target.Hostname(), noProxy) {
		return nil, nil
	}

	var rawProxy string
	if strings.EqualFold(target.Scheme, "https") {
		rawProxy = firstNonEmptyEnv("HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy")
	} else {
		rawProxy = firstNonEmptyEnv("HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy")
	}
	if rawProxy == "" {
		return nil, nil
	}
	return parseProxyToken(rawProxy, "http")
}

func isLoopbackHost(host string) bool {
	h := strings.TrimSpace(host)
	if h == "" {
		return false
	}
	if strings.EqualFold(h, "localhost") {
		return true
	}
	if ip, err := netip.ParseAddr(h); err == nil {
		return ip.IsLoopback()
	}
	return false
}

func resolveOSProxyCached(target *url.URL) (*url.URL, error) {
	key := strings.ToLower(target.Scheme) + "://" + strings.ToLower(target.Host)
	now := time.Now()

	osProxyMu.Lock()
	if entry, ok := osProxyCache[key]; ok && now.Before(entry.expiresAt) {
		osProxyMu.Unlock()
		if entry.proxyURL == nil {
			return nil, nil
		}
		cp := *entry.proxyURL
		return &cp, nil
	}
	osProxyMu.Unlock()

	resolved, err := resolveOSProxy(target)
	if err != nil {
		// Fail open to direct connections when system proxy discovery fails transiently.
		return nil, nil
	}

	var stored *url.URL
	if resolved != nil {
		cp := *resolved
		stored = &cp
	}

	osProxyMu.Lock()
	if len(osProxyCache) > 64 {
		clear(osProxyCache)
	}
	osProxyCache[key] = cachedProxyEntry{
		proxyURL:  stored,
		expiresAt: time.Now().Add(osProxyCacheTTL),
	}
	osProxyMu.Unlock()

	return resolved, nil
}

// parseWindowsProxyForScheme parses Windows WinINet/WinHTTP proxy strings
// (e.g. "127.0.0.1:7890", "http=127.0.0.1:7890;https=127.0.0.1:7890",
// "socks=127.0.0.1:10808", or PAC responses like "PROXY 127.0.0.1:7890; DIRECT").
func parseWindowsProxyForScheme(proxyConfig, targetScheme string) (*url.URL, error) {
	trimmed := strings.TrimSpace(proxyConfig)
	if trimmed == "" {
		return nil, nil
	}

	reqScheme := strings.ToLower(strings.TrimSpace(targetScheme))
	byScheme := make(map[string]string)
	var orderedTokens []string

	// WinINet splits entries with ';', though PAC or custom configs can use whitespace too.
	for _, rawPart := range strings.Split(trimmed, ";") {
		part := strings.TrimSpace(rawPart)
		if part == "" {
			continue
		}
		if eq := strings.IndexByte(part, '='); eq > 0 {
			k := strings.ToLower(strings.TrimSpace(part[:eq]))
			v := strings.TrimSpace(part[eq+1:])
			if v != "" {
				byScheme[k] = v
			}
			continue
		}
		orderedTokens = append(orderedTokens, part)
	}

	if len(byScheme) > 0 {
		var order []string
		if reqScheme == "http" {
			order = []string{"http", "https", "socks5", "socks5h", "socks"}
		} else {
			order = []string{"https", "http", "socks5", "socks5h", "socks"}
		}
		for _, k := range order {
			if raw, ok := byScheme[k]; ok {
				defaultScheme := "http"
				if strings.HasPrefix(k, "socks") {
					defaultScheme = "socks5"
				}
				if u, err := parseProxyToken(raw, defaultScheme); err == nil && u != nil {
					return u, nil
				}
			}
		}
	}

	for _, tok := range orderedTokens {
		u, err := parseProxyToken(tok, "http")
		if err == nil && u != nil {
			return u, nil
		}
	}

	return nil, nil
}

func parseProxyToken(token, defaultScheme string) (*url.URL, error) {
	s := strings.TrimSpace(token)
	if s == "" || strings.EqualFold(s, "DIRECT") {
		return nil, nil
	}

	// Handle PAC formats such as "PROXY host:port", "HTTPS host:port", "SOCKS5 host:port".
	fields := strings.Fields(s)
	if len(fields) == 2 {
		kind := strings.ToUpper(fields[0])
		addr := fields[1]
		switch kind {
		case "PROXY", "HTTP":
			s = "http://" + addr
		case "HTTPS":
			s = "https://" + addr
		case "SOCKS", "SOCKS5":
			s = "socks5://" + addr
		default:
			return nil, nil
		}
	} else if !strings.Contains(s, "://") {
		s = defaultScheme + "://" + s
	}

	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return nil, err
	}
	return u, nil
}

func shouldBypassProxy(hostname, bypassList string) bool {
	host := strings.ToLower(strings.TrimSpace(hostname))
	if host == "" {
		return false
	}
	if isLoopbackHost(host) {
		return true
	}

	hostAddr, hostErr := netip.ParseAddr(host)
	hostIsIP := hostErr == nil
	isLocal := !hostIsIP && !strings.Contains(host, ".")

	for _, rawRule := range strings.FieldsFunc(bypassList, func(r rune) bool {
		return r == ';' || r == ',' || r == ' ' || r == '\t'
	}) {
		rule := strings.ToLower(strings.TrimSpace(rawRule))
		if rule == "" {
			continue
		}
		if rule == "<local>" {
			if isLocal {
				return true
			}
			continue
		}
		if hostIsIP && strings.Contains(rule, "/") {
			if prefix, err := netip.ParsePrefix(rule); err == nil && prefix.Contains(hostAddr) {
				return true
			}
		}
		if strings.Contains(rule, "*") {
			if matchWildcardPattern(rule, host) {
				return true
			}
			continue
		}
		if strings.HasPrefix(rule, ".") && strings.HasSuffix(host, rule) {
			return true
		}
		if host == rule {
			return true
		}
	}
	return false
}

func matchWildcardPattern(pattern, value string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return value == pattern
	}
	pos := 0
	for i, part := range parts {
		if part == "" {
			continue
		}
		idx := strings.Index(value[pos:], part)
		if idx < 0 {
			return false
		}
		if i == 0 && pattern[0] != '*' && idx != 0 {
			return false
		}
		pos += idx + len(part)
	}
	if pattern[len(pattern)-1] != '*' && !strings.HasSuffix(value, parts[len(parts)-1]) {
		return false
	}
	return true
}
