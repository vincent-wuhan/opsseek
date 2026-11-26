package process

import (
	"testing"
	"time"
)

func TestAccessURL(t *testing.T) {
	tests := []struct {
		name     string
		listen   string
		basePath string
		want     string
	}{
		{name: "wildcard ipv4", listen: ":8080", basePath: "/opsseek", want: "http://localhost:8080/opsseek/"},
		{name: "wildcard ipv6", listen: "[::]:9090", basePath: "/", want: "http://localhost:9090/"},
		{name: "explicit host", listen: "127.0.0.1:8080", basePath: "/opsseek", want: "http://127.0.0.1:8080/opsseek/"},
		{name: "explicit ipv6", listen: "[2001:db8::1]:8080", basePath: "/opsseek", want: "http://[2001:db8::1]:8080/opsseek/"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := accessURL(test.listen, test.basePath); got != test.want {
				t.Fatalf("accessURL(%q, %q) = %q, want %q", test.listen, test.basePath, got, test.want)
			}
		})
	}
}

func TestNATSWakeInterval(t *testing.T) {
	for _, test := range []struct {
		lease time.Duration
		want  time.Duration
	}{
		{lease: 10 * time.Second, want: 15 * time.Second},
		{lease: 45 * time.Second, want: 22500 * time.Millisecond},
		{lease: 2 * time.Minute, want: 30 * time.Second},
	} {
		if got := natsWakeInterval(test.lease); got != test.want {
			t.Fatalf("natsWakeInterval(%s) = %s, want %s", test.lease, got, test.want)
		}
	}
}
