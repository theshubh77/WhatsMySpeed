//go:build !windows

package speedtest

import "net/url"

func resolveOSProxy(_ *url.URL) (*url.URL, error) {
	return nil, nil
}
