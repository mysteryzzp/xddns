package ali

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/mysteryzzp/xddns/config"
	"github.com/mysteryzzp/xddns/dns"
)

func intPtr(v int) *int    { return &v }
func boolPtr(v bool) *bool { return &v }

func setupAliTestServer(t *testing.T, handler func(action string, q url.Values, w http.ResponseWriter)) *DnsAli {
	t.Helper()
	cfgPath := filepath.Join(t.TempDir(), "xddns-config.yaml")
	cfg := "ali:\n  region: cn-shenzhen\n  key_id: test-id\n  key_secret: test-secret\n"
	if err := os.WriteFile(cfgPath, []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}
	if err := config.Init(cfgPath); err != nil {
		t.Fatal(err)
	}
	origBase := _ALI_API_BASE
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(r.Header.Get("x-acs-action"), r.URL.Query(), w)
	}))
	t.Cleanup(func() {
		srv.Close()
		_ALI_API_BASE = origBase
	})
	_ALI_API_BASE = srv.URL + "/%s"
	return New()
}

func TestAliEditRecordPreservesTTLAndPriority(t *testing.T) {
	var lastUpdate url.Values
	client := setupAliTestServer(t, func(action string, q url.Values, w http.ResponseWriter) {
		switch action {
		case "DescribeDomains":
			_, _ = w.Write([]byte(`{"TotalCount":1,"Domains":{"Domain":[{"DomainName":"example.com","DomainId":"d1"}]}}`))
		case "DescribeSubDomainRecords":
			_, _ = w.Write([]byte(`{"TotalCount":2,"DomainRecords":{"Record":[{"RecordId":"r1","Type":"A","Status":"ENABLE","Value":"1.2.3.4","TTL":120,"Priority":10,"Weight":5,"RR":"www"},{"RecordId":"r2","Type":"A","Status":"ENABLE","Value":"9.9.9.9","TTL":120,"Priority":10,"Weight":5,"RR":"www"}]}}`))
		case "UpdateDomainRecord":
			lastUpdate = q
			_, _ = w.Write([]byte(`{"RequestId":"req","RecordId":"r1"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	records, err := client.QueryRecords(dns.QueryRecordParams{Domain: "WWW.Example.COM", Type: "A"})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].TTL != 120 || records[0].Priority != 10 || records[0].Weight != 5 {
		t.Fatalf("unexpected record: %+v", records)
	}

	// 值未变化时不调用更新接口
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "1.2.3.4",
	}); err != nil {
		t.Fatal(err)
	}
	if lastUpdate != nil {
		t.Fatalf("expected no update call, got %v", lastUpdate)
	}

	// 未传 TTL/Priority 时保留原值，且只更新第一条记录，不删除重复记录
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
	}); err != nil {
		t.Fatal(err)
	}
	if lastUpdate.Get("TTL") != "120" || lastUpdate.Get("Priority") != "10" || lastUpdate.Get("Value") != "5.6.7.8" {
		t.Fatalf("unexpected update query: %v", lastUpdate)
	}

	// 显式传入时覆盖
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		TTL: intPtr(300), Priority: intPtr(20),
	}); err != nil {
		t.Fatal(err)
	}
	if lastUpdate.Get("TTL") != "300" || lastUpdate.Get("Priority") != "20" {
		t.Fatalf("unexpected update query: %v", lastUpdate)
	}

	// 不支持的字段返回明确错误
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		Enabled: boolPtr(false),
	}); !errors.Is(err, dns.ErrUnsupportedField) {
		t.Fatalf("expected unsupported field error, got %v", err)
	}
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		Enabled: boolPtr(true),
	}); !errors.Is(err, dns.ErrUnsupportedField) {
		t.Fatalf("expected unsupported field error for enabled=true, got %v", err)
	}
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		Proxied: boolPtr(true),
	}); !errors.Is(err, dns.ErrUnsupportedField) {
		t.Fatalf("expected unsupported field error, got %v", err)
	}
}

func TestAliAddRecordPriority(t *testing.T) {
	var lastAdd url.Values
	client := setupAliTestServer(t, func(action string, q url.Values, w http.ResponseWriter) {
		switch action {
		case "DescribeDomains":
			_, _ = w.Write([]byte(`{"TotalCount":1,"Domains":{"Domain":[{"DomainName":"example.com","DomainId":"d1"}]}}`))
		case "AddDomainRecord":
			lastAdd = q
			_, _ = w.Write([]byte(`{"RequestId":"req","RecordId":"r2"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "A", Value: "1.2.3.4", TTL: intPtr(300),
	}); err != nil {
		t.Fatal(err)
	}
	if lastAdd.Get("Priority") != "" {
		t.Fatalf("non-MX record should not send priority, got %v", lastAdd)
	}
	if lastAdd.Get("TTL") != "300" {
		t.Fatalf("unexpected TTL: %v", lastAdd)
	}

	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "MX", Value: "mail.example.com",
	}); err != nil {
		t.Fatal(err)
	}
	if lastAdd.Get("Priority") != "1" {
		t.Fatalf("MX record should default priority to 1, got %v", lastAdd)
	}
	if lastAdd.Get("TTL") != "" {
		t.Fatalf("unset TTL should be omitted and left to provider, got %v", lastAdd)
	}

	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "A", Value: "1.2.3.4", Priority: intPtr(5),
	}); err != nil {
		t.Fatal(err)
	}
	if lastAdd.Get("Priority") != "5" {
		t.Fatalf("explicit priority should be sent, got %v", lastAdd)
	}

	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "A", Value: "1.2.3.4", TTL: intPtr(0),
	}); !errors.Is(err, dns.ErrInvalidField) {
		t.Fatalf("expected invalid ttl error, got %v", err)
	}

	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "A", Value: "1.2.3.4", Enabled: boolPtr(true),
	}); !errors.Is(err, dns.ErrUnsupportedField) {
		t.Fatalf("expected enabled unsupported error, got %v", err)
	}
}
