package application

import (
	"net/netip"
	"net/url"
	"sort"
	"strings"
)

func sortInstanceEndpoints(values []string) {
	isIPv6 := func(value string) bool {
		if address, err := netip.ParseAddr(strings.Trim(value, "[]")); err == nil {
			return address.Is6()
		}
		if !strings.Contains(value, "://") {
			value = "//" + value
		}
		parsed, err := url.Parse(value)
		if err != nil {
			return false
		}
		address, err := netip.ParseAddr(parsed.Hostname())
		return err == nil && address.Is6()
	}
	sort.SliceStable(values, func(i, j int) bool {
		left, right := isIPv6(values[i]), isIPv6(values[j])
		if left != right {
			return !left
		}
		return values[i] < values[j]
	})
}
