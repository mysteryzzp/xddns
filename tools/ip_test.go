package tools

import (
	"fmt"
	"os"
	"testing"
)

func TestIp(t *testing.T) {
	if os.Getenv("XDDNS_INTEGRATION_TEST") == "" {
		t.Skip("set XDDNS_INTEGRATION_TEST=1 to run network integration test")
	}
	fmt.Println(GetExternalIpv4())
	fmt.Println(GetExternalIpv6())
	t.FailNow()
}
