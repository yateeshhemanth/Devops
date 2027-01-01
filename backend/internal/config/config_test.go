package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSecurity(t *testing.T) {
	cfg, err := ParseSecurity("")
	if err != nil || len(cfg.APIKeys) != 0 {
		t.Fatalf("empty input: %v %+v", err, cfg)
	}

	cfg, err = ParseSecurity("placeholder-admin:admin, placeholder-viewer:viewer")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKeys["placeholder-admin"] != "admin" || cfg.APIKeys["placeholder-viewer"] != "viewer" {
		t.Errorf("unexpected keys: %+v", cfg.APIKeys)
	}

	for _, bad := range []string{"nokey", ":admin", "token:", "a:b:c"} {
		if _, err := ParseSecurity(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestLoadHosts(t *testing.T) {
	hosts, err := LoadHosts("")
	if err != nil || hosts != nil {
		t.Fatalf("empty path: %v %+v", err, hosts)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "hosts.json")
	if err := os.WriteFile(path, []byte(`[{"id":"host-1","name":"kvm-host-01","cpuCapacity":8}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	hosts, err = LoadHosts(path)
	if err != nil || len(hosts) != 1 || hosts[0].Name != "kvm-host-01" {
		t.Fatalf("load: %v %+v", err, hosts)
	}

	if _, err := LoadHosts(filepath.Join(dir, "missing.json")); err == nil {
		t.Error("expected error for missing file")
	}

	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("{"), 0o644)
	if _, err := LoadHosts(bad); err == nil {
		t.Error("expected error for invalid json")
	}
}
