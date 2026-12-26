package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mysteryzzp/xddns/config"
	"github.com/mysteryzzp/xddns/dns"
)

type fakeDNS struct {
	domains []dns.Domain
}

func (f *fakeDNS) ListMainDomains() ([]dns.Domain, error) { return f.domains, nil }
func (f *fakeDNS) ListAllRecords(string) ([]dns.Record, error) {
	return nil, nil
}
func (f *fakeDNS) QueryRecords(dns.QueryRecordParams) ([]dns.Record, error) {
	return nil, nil
}
func (f *fakeDNS) AddRecord(dns.AddRecordParams) error   { return nil }
func (f *fakeDNS) EditRecord(dns.EditRecordParams) error { return nil }
func (f *fakeDNS) DelRecord(dns.DelRecordParams) error   { return nil }

func resetTestClients() {
	_aliClient = nil
	_cloudflareClient = nil
	config.Config = nil
}

func loadTestConfig(t *testing.T, content string) {
	t.Helper()
	cfgPath := filepath.Join(t.TempDir(), "xddns-config.yaml")
	if err := os.WriteFile(cfgPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := config.Init(cfgPath); err != nil {
		t.Fatal(err)
	}
}

func TestObtainClientNilConfig(t *testing.T) {
	defer resetTestClients()
	resetTestClients()

	c, err := obtainClient("", "izzp.me")
	if err == nil || c != nil {
		t.Fatalf("expected error for nil config, got client=%v err=%v", c, err)
	}
}

func TestObtainClientRegisterValidation(t *testing.T) {
	defer resetTestClients()
	resetTestClients()
	loadTestConfig(t, "cloudflare:\n  token: test-token\n")

	if c, err := obtainClient("ali", "izzp.me"); err == nil || c != nil {
		t.Fatalf("expected error when ali is unconfigured, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("unknown", "izzp.me"); err == nil || c != nil {
		t.Fatalf("expected error for unknown register, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("cf", "izzp.me"); err != nil || c == nil {
		t.Fatalf("expected cf client, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("cloudflare", "izzp.me"); err != nil || c == nil {
		t.Fatalf("expected cloudflare client, got client=%v err=%v", c, err)
	}
}

func TestObtainClientNoProvidersConfigured(t *testing.T) {
	defer resetTestClients()
	resetTestClients()
	loadTestConfig(t, "ali: {}\ncloudflare: {}\n")

	if c, err := obtainClient("", "izzp.me"); err == nil || c != nil {
		t.Fatalf("expected error when no provider is configured, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("cf", "izzp.me"); err == nil || c != nil {
		t.Fatalf("expected error when cf is unconfigured, got client=%v err=%v", c, err)
	}
}

func TestObtainClientSingleProviderNoDetect(t *testing.T) {
	defer resetTestClients()
	resetTestClients()
	loadTestConfig(t, "cloudflare:\n  token: test-token\n")

	fakeCF := &fakeDNS{domains: []dns.Domain{{Name: "izzp.me", Id: "z1"}}}
	_cloudflareClient = fakeCF

	if c, err := obtainClient("", "izzp.me"); err != nil || c != fakeCF {
		t.Fatalf("expected fakeCF for izzp.me, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("", "www.izzp.me"); err != nil || c != fakeCF {
		t.Fatalf("expected fakeCF for www.izzp.me, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("", "notizzp.me"); err != nil || c != fakeCF {
		t.Fatalf("expected single provider to be used without guessing, got client=%v err=%v", c, err)
	}
}

func TestObtainClientMultipleProvidersRequireSelection(t *testing.T) {
	defer resetTestClients()
	resetTestClients()
	loadTestConfig(t, "ali:\n  key_id: k\n  key_secret: s\n  region: cn-shenzhen\ncloudflare:\n  token: test-token\n")

	if c, err := obtainClient("", "izzp.me"); err == nil || c != nil {
		t.Fatalf("expected error when multiple providers configured without register or domains, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("cf", "izzp.me"); err != nil || c != _cloudflareClient {
		t.Fatalf("expected cloudflare client, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("ali", "izzp.me"); err != nil || c != _aliClient {
		t.Fatalf("expected ali client, got client=%v err=%v", c, err)
	}
}

func TestObtainClientMatchConfiguredDomains(t *testing.T) {
	defer resetTestClients()
	resetTestClients()
	loadTestConfig(t, "ali:\n  key_id: k\n  key_secret: s\n  region: cn-shenzhen\n  domains:\n    - ali.example.com\ncloudflare:\n  token: test-token\n  domains:\n    - cf.example.com\n")

	if c, err := obtainClient("", "www.ali.example.com"); err != nil || c != _aliClient {
		t.Fatalf("expected ali client, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("", "cf.example.com"); err != nil || c != _cloudflareClient {
		t.Fatalf("expected cloudflare client, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("", "other.com"); err == nil || c != nil {
		t.Fatalf("expected error for unmatched domain, got client=%v err=%v", c, err)
	}
}

func TestMatchDomainCaseInsensitive(t *testing.T) {
	if !matchDomain("WWW.Example.COM", "example.com") {
		t.Fatal("expected case-insensitive subdomain match")
	}
	if !matchDomain("example.com.", "EXAMPLE.COM") {
		t.Fatal("expected case-insensitive root domain match with trailing dot")
	}
	if matchDomain("notexample.com", "example.com") {
		t.Fatal("unexpected suffix match")
	}
}

func TestObtainClientMatchConfiguredDomainsCaseInsensitive(t *testing.T) {
	defer resetTestClients()
	resetTestClients()
	loadTestConfig(t, "ali:\n  key_id: k\n  key_secret: s\n  region: cn-shenzhen\n  domains:\n    - Ali.Example.COM\ncloudflare:\n  token: test-token\n  domains:\n    - CF.Example.COM\n")

	if c, err := obtainClient("", "WWW.ali.example.com"); err != nil || c != _aliClient {
		t.Fatalf("expected ali client for mixed-case domain, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("", "cf.example.com."); err != nil || c != _cloudflareClient {
		t.Fatalf("expected cloudflare client for mixed-case trailing-dot domain, got client=%v err=%v", c, err)
	}
}

func TestObtainClientDuplicateDomainRequiresRegister(t *testing.T) {
	defer resetTestClients()
	resetTestClients()
	loadTestConfig(t, "ali:\n  key_id: k\n  key_secret: s\n  region: cn-shenzhen\n  domains:\n    - shared.com\ncloudflare:\n  token: test-token\n  domains:\n    - shared.com\n    - cf.example.com\n")

	if c, err := obtainClient("", "a.shared.com"); err == nil || c != nil {
		t.Fatalf("expected error for duplicate domain, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("ali", "a.shared.com"); err != nil || c != _aliClient {
		t.Fatalf("expected ali client, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("cf", "a.shared.com"); err != nil || c != _cloudflareClient {
		t.Fatalf("expected cloudflare client, got client=%v err=%v", c, err)
	}
	if c, err := obtainClient("", "cf.example.com"); err != nil || c != _cloudflareClient {
		t.Fatalf("expected cloudflare client for non-duplicate domain, got client=%v err=%v", c, err)
	}
}
