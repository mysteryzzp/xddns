package cf

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/mysteryzzp/xddns/config"
)

func TestCloudFlareListAllRecordsAndPagination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false}`))
			return
		}
		switch r.URL.Path {
		case "/zones":
			page := r.URL.Query().Get("page")
			if page == "" || page == "1" {
				_ = json.NewEncoder(w).Encode(ZonesRes{
					Success: true,
					ResultInfo: ResultInfo{
						Count:      1,
						Page:       1,
						PerPage:    50,
						TotalCount: 2,
					},
					Result: []Zone{{Id: "zone-1", Name: "example.com"}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(ZonesRes{
				Success: true,
				ResultInfo: ResultInfo{
					Count:      1,
					Page:       2,
					PerPage:    50,
					TotalCount: 2,
				},
				Result: []Zone{{Id: "zone-2", Name: "izzp.me"}},
			})
		case "/zones/zone-2/dns_records":
			page := r.URL.Query().Get("page")
			if page == "" || page == "1" {
				_ = json.NewEncoder(w).Encode(ApiListRes{
					ResultInfo: ResultInfo{Count: 1, Page: 1, PerPage: 100, TotalCount: 2},
					Result: []Record{
						{ID: "r1", Name: "izzp.me", Type: "A", Content: "1.2.3.4", TTL: 1, Proxied: true},
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(ApiListRes{
				ResultInfo: ResultInfo{Count: 1, Page: 2, PerPage: 100, TotalCount: 2},
				Result: []Record{
					{ID: "r2", Name: "www.izzp.me", Type: "A", Content: "5.6.7.8", TTL: 120, Proxied: false},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	origBase := _CF_API
	_CF_API = srv.URL
	defer func() { _CF_API = origBase }()

	cfgPath := filepath.Join(t.TempDir(), "xddns-config.yaml")
	if err := os.WriteFile(cfgPath, []byte("cloudflare:\n  token: test-token\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := config.Init(cfgPath); err != nil {
		t.Fatal(err)
	}

	client := New()
	records, err := client.ListAllRecords("izzp.me")
	if err != nil {
		t.Fatalf("ListAllRecords failed: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}
	if records[0].Domain != "izzp.me" || records[1].Domain != "www.izzp.me" {
		t.Fatalf("unexpected records: %+v", records)
	}

	if _, err := client.ListAllRecords("notizzp.me"); err == nil {
		t.Fatalf("expected error for non-matching domain notizzp.me")
	}
}
