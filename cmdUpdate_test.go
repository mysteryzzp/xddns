package main

import (
	"testing"

	"github.com/mysteryzzp/xddns/tools"
)

func TestValidateUpdateIPv6Source(t *testing.T) {
	if err := validateUpdateIPv6Source("2001:db8::1", tools.IPv6SourceLocal, false); err != nil {
		t.Fatalf("local ipv6 should be accepted: %v", err)
	}
	if err := validateUpdateIPv6Source("2001:db8::ff:fe00:1", tools.IPv6SourceEUI64, false); err != nil {
		t.Fatalf("eui64 ipv6 should be accepted by default: %v", err)
	}
	if err := validateUpdateIPv6Source("2001:db8::ff:fe00:1", tools.IPv6SourceEUI64, true); err != nil {
		t.Fatalf("eui64 ipv6 should be accepted with --allow-remote: %v", err)
	}
	if err := validateUpdateIPv6Source("2001:db8::2", tools.IPv6SourceRemote, false); err == nil {
		t.Fatal("remote ipv6 should be rejected by default")
	}
	if err := validateUpdateIPv6Source("2001:db8::2", tools.IPv6SourceRemote, true); err != nil {
		t.Fatalf("remote ipv6 should be accepted with --allow-remote: %v", err)
	}
	if err := validateUpdateIPv6Source("2001:db8::3", tools.IPv6Source("other"), true); err == nil {
		t.Fatal("unknown ipv6 source should be rejected")
	}
}
