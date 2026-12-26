package cf

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mysteryzzp/xddns/config"
	"github.com/mysteryzzp/xddns/dns"
)

func boolPtr(v bool) *bool { return &v }
func intPtr(v int) *int    { return &v }

func setupCFTestServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) *DnsCloudFlare {
	t.Helper()
	cfgPath := filepath.Join(t.TempDir(), "xddns-config.yaml")
	if err := os.WriteFile(cfgPath, []byte("cloudflare:\n  token: test-token\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := config.Init(cfgPath); err != nil {
		t.Fatal(err)
	}
	origBase := _CF_API
	srv := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(func() {
		srv.Close()
		_CF_API = origBase
	})
	_CF_API = srv.URL
	return New()
}

func TestCloudFlareEditRecordPreservesAndUpdatesFields(t *testing.T) {
	var lastBody map[string]any
	patchCount := 0
	client := setupCFTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/zones":
			_ = json.NewEncoder(w).Encode(ZonesRes{
				Success:    true,
				ResultInfo: ResultInfo{Count: 1, Page: 1, PerPage: 50, TotalCount: 1},
				Result:     []Zone{{Id: "z1", Name: "example.com"}},
			})
		case r.URL.Path == "/zones/z1/dns_records" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(ApiListRes{
				ResultInfo: ResultInfo{Count: 1, Page: 1, PerPage: 100, TotalCount: 1},
				Result: []Record{{
					ID: "r1", Name: "www.example.com", Type: "A",
					Content: "1.2.3.4", TTL: 120, Proxied: false,
				}},
			})
		case r.URL.Path == "/zones/z1/dns_records/r1" && r.Method == http.MethodPatch:
			patchCount++
			body, _ := io.ReadAll(r.Body)
			lastBody = nil
			_ = json.Unmarshal(body, &lastBody)
			_ = json.NewEncoder(w).Encode(apiResult{Success: true})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	records, err := client.QueryRecords(dns.QueryRecordParams{Domain: "WWW.Example.COM", Type: "A"})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].TTL != 120 || records[0].Proxied {
		t.Fatalf("unexpected record: %+v", records)
	}

	// 值未变化时不调用更新接口
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "1.2.3.4",
	}); err != nil {
		t.Fatal(err)
	}
	if patchCount != 0 {
		t.Fatalf("expected no patch call, got %d", patchCount)
	}

	// 未传 TTL/Proxied 时保留原值
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
	}); err != nil {
		t.Fatal(err)
	}
	if lastBody["content"] != "5.6.7.8" || lastBody["ttl"] != float64(120) || lastBody["proxied"] != false {
		t.Fatalf("unexpected update body: %v", lastBody)
	}

	// 开启代理但未传 TTL，原 TTL 不满足要求时明确报错
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		Proxied: boolPtr(true),
	}); !errors.Is(err, dns.ErrInvalidField) {
		t.Fatalf("expected ttl error when enabling proxy without ttl, got %v", err)
	}

	// 显式开启代理并传 TTL=1
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		Proxied: boolPtr(true), TTL: intPtr(1),
	}); err != nil {
		t.Fatal(err)
	}
	if lastBody["proxied"] != true || lastBody["ttl"] != float64(1) {
		t.Fatalf("unexpected proxied update body: %v", lastBody)
	}

	// 显式开启代理又指定非 1 的 TTL 应报错
	err = client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		Proxied: boolPtr(true), TTL: intPtr(300),
	})
	if err == nil || !strings.Contains(err.Error(), "ttl=1") {
		t.Fatalf("expected ttl conflict error, got %v", err)
	}

	// 关闭代理需要显式发送 false
	if err := client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		Proxied: boolPtr(false), TTL: intPtr(600),
	}); err != nil {
		t.Fatal(err)
	}
	if lastBody["proxied"] != false || lastBody["ttl"] != float64(600) {
		t.Fatalf("unexpected unproxied update body: %v", lastBody)
	}

	// Cloudflare 不支持修改启用状态
	err = client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		Enabled: boolPtr(false),
	})
	if !errors.Is(err, dns.ErrUnsupportedField) {
		t.Fatalf("expected unsupported field error, got %v", err)
	}
	err = client.EditRecord(dns.EditRecordParams{
		Domain: "www.example.com", Type: "A", Value: "5.6.7.8",
		Enabled: boolPtr(true),
	})
	if !errors.Is(err, dns.ErrUnsupportedField) {
		t.Fatalf("expected unsupported field error for enabled=true, got %v", err)
	}
	if patchCount != 3 {
		t.Fatalf("expected 3 patch calls, got %d", patchCount)
	}
}

func TestCloudFlareAddRecordSendsProxiedAndTTL(t *testing.T) {
	var lastBody map[string]any
	client := setupCFTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/zones":
			_ = json.NewEncoder(w).Encode(ZonesRes{
				Success:    true,
				ResultInfo: ResultInfo{Count: 1, Page: 1, PerPage: 50, TotalCount: 1},
				Result:     []Zone{{Id: "z1", Name: "example.com"}},
			})
		case r.URL.Path == "/zones/z1/dns_records" && r.Method == http.MethodPost:
			body, _ := io.ReadAll(r.Body)
			lastBody = nil
			_ = json.Unmarshal(body, &lastBody)
			_ = json.NewEncoder(w).Encode(apiResult{Success: true})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "A", Value: "1.2.3.4",
		TTL: intPtr(1), Proxied: boolPtr(true),
	}); err != nil {
		t.Fatal(err)
	}
	if lastBody["proxied"] != true || lastBody["ttl"] != float64(1) {
		t.Fatalf("unexpected create body: %v", lastBody)
	}
	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "A", Value: "1.2.3.4",
		TTL: intPtr(300), Proxied: boolPtr(true),
	}); !errors.Is(err, dns.ErrInvalidField) {
		t.Fatalf("expected ttl conflict error for proxied create, got %v", err)
	}
	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "A", Value: "1.2.3.4",
		TTL: intPtr(30),
	}); !errors.Is(err, dns.ErrInvalidField) {
		t.Fatalf("expected invalid ttl error, got %v", err)
	}
	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "A", Value: "1.2.3.4",
	}); err != nil {
		t.Fatal(err)
	}
	if _, ok := lastBody["ttl"]; ok {
		t.Fatalf("unset TTL should be omitted and left to provider, got body: %v", lastBody)
	}
	if err := client.AddRecord(dns.AddRecordParams{
		Domain: "a.example.com", Type: "A", Value: "1.2.3.4", Enabled: boolPtr(true),
	}); !errors.Is(err, dns.ErrUnsupportedField) {
		t.Fatalf("expected enabled unsupported error, got %v", err)
	}
}
