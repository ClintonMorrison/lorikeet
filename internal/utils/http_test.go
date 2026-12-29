package utils

import (
	"net/http"
	"testing"
)

func TestGetIpFromRequest(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		forwarded  []string
		expected   string
	}{
		{"no proxy", "203.0.113.7:5000", nil, "203.0.113.7"},
		{"no proxy, header faked", "203.0.113.7:5000", []string{"1.2.3.4"}, "203.0.113.7"},
		{"one proxy", "127.0.0.1:5000", []string{"203.0.113.7"}, "203.0.113.7"},
		{"one proxy, header faked", "127.0.0.1:5000", []string{"1.2.3.4, 203.0.113.7"}, "203.0.113.7"},
		{"two proxies", "127.0.0.1:5000", []string{"203.0.113.7, 172.17.0.1"}, "203.0.113.7"},
		{"two proxies, header faked", "127.0.0.1:5000", []string{"1.2.3.4, 203.0.113.7, 172.17.0.1"}, "203.0.113.7"},
		{"private address faked", "127.0.0.1:5000", []string{"10.0.0.1, 203.0.113.7, 172.17.0.1"}, "203.0.113.7"},
		{"repeated headers", "127.0.0.1:5000", []string{"1.2.3.4", "203.0.113.7, 172.17.0.1"}, "203.0.113.7"},
		{"invalid value faked", "127.0.0.1:5000", []string{"nonsense, 203.0.113.7"}, "203.0.113.7"},
		{"invalid value from proxy", "127.0.0.1:5000", []string{"1.2.3.4, nonsense"}, "127.0.0.1"},
		{"only private addresses", "127.0.0.1:5000", []string{"192.168.1.5, 172.17.0.1"}, "192.168.1.5"},
		{"local dev", "[::1]:5000", nil, "::1"},
		{"IPv6", "127.0.0.1:5000", []string{"1.2.3.4, 2001:db8::7, 172.17.0.1"}, "2001:db8::7"},
		{"IPv4 written as IPv6", "127.0.0.1:5000", []string{"::ffff:203.0.113.7"}, "203.0.113.7"},
		{"unknown", "", []string{"1.2.3.4"}, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := &http.Request{RemoteAddr: test.remoteAddr, Header: http.Header{"X-Forwarded-For": test.forwarded}}

			result := GetIpFromRequest(request)
			if result != test.expected {
				t.Errorf("Expected '%s', got '%s'", test.expected, result)
			}
		})
	}
}
