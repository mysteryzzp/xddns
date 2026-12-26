package tools

import (
	"net"
	"testing"
)

func TestPickLocalIPv6(t *testing.T) {
	eui64 := net.ParseIP("2001:db8::ff:fe00:1")
	local := net.ParseIP("2001:db8::1")

	ip, source := pickLocalIPv6([]net.IP{eui64})
	if ip != eui64.String() || source != IPv6SourceEUI64 {
		t.Fatalf("expected eui64 source, got ip=%s source=%s", ip, source)
	}

	ip, source = pickLocalIPv6([]net.IP{local, eui64})
	if ip != eui64.String() || source != IPv6SourceEUI64 {
		t.Fatalf("expected eui64 to be preferred, got ip=%s source=%s", ip, source)
	}

	ip, source = pickLocalIPv6([]net.IP{local})
	if ip != local.String() || source != IPv6SourceLocal {
		t.Fatalf("expected local source, got ip=%s source=%s", ip, source)
	}

	ip, source = pickLocalIPv6(nil)
	if ip != "" || source != "" {
		t.Fatalf("expected empty result, got ip=%s source=%s", ip, source)
	}
}
