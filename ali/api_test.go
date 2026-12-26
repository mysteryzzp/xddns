package ali

import (
	"os"
	"testing"
)

func TestAPI(t *testing.T) {
	if os.Getenv("XDDNS_INTEGRATION_TEST") == "" {
		t.Skip("set XDDNS_INTEGRATION_TEST=1 to run network integration test")
	}
	api.AccessSecretId = ""
	api.AccessSecretKey = ""
	api.Region = "cn-shenzhen"

	res, e := api.Send(&Request{
		Action: "DescribeDomainRecords",
		Query: map[string]string{
			"DomainName": "veikr.com",
		},
	})
	t.Log(e)
	if res != nil {
		t.Log(res.HttpCode)
		t.Log(res.Headers)
		t.Log(string(res.Body))
	}
	t.FailNow()
}
