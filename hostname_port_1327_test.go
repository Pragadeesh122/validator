package validator

import (
	"testing"

	. "github.com/go-playground/assert/v2"
)

func Test_hostnameport_ipv6_issue1327(t *testing.T) {
	type Host struct {
		Addr string `validate:"hostname_port"`
	}

	valid := []string{
		"[2001:DB8::1]:123",
		"[::1]:8080",
		"[2001:cdba:0000:0000:0000:0000:3257:9652]:443",
	}

	for _, addr := range valid {
		h := Host{Addr: addr}
		v := New()
		if err := v.Struct(h); err != nil {
			t.Fatalf("expected %q to be a valid hostname_port, got error: %v", addr, err)
		}
	}
}

func Test_hostnameport_ipv4_issue1327(t *testing.T) {
	type Host struct {
		Addr string `validate:"hostname_port"`
	}

	tests := []struct {
		data     string
		expected bool
	}{
		{"203.0.113.1:123", true},
		{"192.168.1.1:1234", true},
		{"localhost:1234", true},
		{":1234", true},
		{"domain.com:1334", true},
	}

	for _, td := range tests {
		h := Host{Addr: td.data}
		v := New()
		err := v.Struct(h)
		if td.expected != (err == nil) {
			t.Fatalf("Test failed for data: %v Error: %v", td.data, err)
		}
	}
}

func Test_hostnameport_rejects_invalid_issue1327(t *testing.T) {
	type Host struct {
		Addr string `validate:"hostname_port"`
	}

	tests := []struct {
		data     string
		expected bool
	}{
		{"203.0.113.1", false},
		{"2001:DB8::1", false},
		{"[2001:DB8::1]", false},
		{"missing.port", false},
		{"2001:DB8::1:123", false},
		{"[bad:::1]:80", false},
		{"[2001:DB8::1]:0", false},
		{"[2001:DB8::1]:99999", false},
		{"203.0.113.1:0", false},
		{"203.0.113.1:65536", false},
		{"bad..domain.name:234", false},
		{"not an ip]:80", false},
	}

	for _, td := range tests {
		h := Host{Addr: td.data}
		v := New()
		err := v.Struct(h)
		if td.expected != (err == nil) {
			t.Fatalf("Test failed for data: %v Error: %v", td.data, err)
		}
	}
}

func Test_hostnameRFC1123_ips_issue1327(t *testing.T) {
	tests := []struct {
		param    string
		expected bool
	}{
		{"192.168.0.1", true},
		{"203.0.113.1", true},
		{"2001:cdba:0000:0000:0000:0000:3257:9652", false},
		{"2001:cdba::3257:9652", false},
		{"[2001:DB8::1]", false},
	}

	validate := New()

	for i, test := range tests {
		errs := validate.Var(test.param, "hostname_rfc1123")

		if test.expected {
			if !IsEqual(errs, nil) {
				t.Fatalf("Index: %d hostname_rfc1123 failed Error: %v", i, errs)
			}
		} else {
			if IsEqual(errs, nil) {
				t.Fatalf("Index: %d hostname_rfc1123 failed Error: %v", i, errs)
			} else {
				val := getError(errs, "", "")
				if val.Tag() != "hostname_rfc1123" {
					t.Fatalf("Index: %d hostname_rfc1123 failed Error: %v", i, errs)
				}
			}
		}
	}
}
