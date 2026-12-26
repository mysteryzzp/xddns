package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitKeepsPreviousConfigOnFailure(t *testing.T) {
	good := filepath.Join(t.TempDir(), "good.yaml")
	if err := os.WriteFile(good, []byte("cloudflare:\n  token: keep-me\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Init(good); err != nil {
		t.Fatal(err)
	}
	if Config == nil || Config.CloudFlare.Token != "keep-me" {
		t.Fatalf("unexpected config after successful init: %+v", Config)
	}

	bad := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(bad, []byte("cloudflare: [oops\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Init(bad); err == nil {
		t.Fatal("expected decode error")
	}
	if Config == nil || Config.CloudFlare.Token != "keep-me" {
		t.Fatalf("failed init should keep previous config, got %+v", Config)
	}

	missing := filepath.Join(t.TempDir(), "missing.yaml")
	if err := Init(missing); err == nil {
		t.Fatal("expected open error")
	}
	if Config == nil || Config.CloudFlare.Token != "keep-me" {
		t.Fatalf("failed init should keep previous config, got %+v", Config)
	}
}
