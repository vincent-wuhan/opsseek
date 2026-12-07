package application

import (
	"reflect"
	"testing"
)

func TestSortInstanceEndpointsIPv6Last(t *testing.T) {
	values := []string{"[::1]:8080", "service.example:8080", "https://[2001:db8::1]:443", "10.0.0.1:8080", "2001:db8::2", "[fe80::1%eth0]:8080", "https://service.example/api"}
	sortInstanceEndpoints(values)
	want := []string{"10.0.0.1:8080", "https://service.example/api", "service.example:8080", "2001:db8::2", "[::1]:8080", "[fe80::1%eth0]:8080", "https://[2001:db8::1]:443"}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("endpoints=%v, want %v", values, want)
	}
	sortInstanceEndpoints(nil)
	sortInstanceEndpoints([]string{})
}
