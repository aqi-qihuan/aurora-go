package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_RateLimitDefaultEnabled(t *testing.T) {
	dir := t.TempDir()

	// 配置中不写 rate_limit 时应默认开启限流
	p1 := filepath.Join(dir, "config1.yaml")
	if err := os.WriteFile(p1, []byte("server:\n  port: 8080\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg1, err := Load(p1)
	if err != nil {
		t.Fatalf("Load config1: %v", err)
	}
	if !cfg1.RateLimit.Enabled {
		t.Errorf("rate_limit.enabled default = false; want true")
	}

	// 配置文件显式关闭时应生效
	p2 := filepath.Join(dir, "config2.yaml")
	if err := os.WriteFile(p2, []byte("rate_limit:\n  enabled: false\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg2, err := Load(p2)
	if err != nil {
		t.Fatalf("Load config2: %v", err)
	}
	if cfg2.RateLimit.Enabled {
		t.Errorf("rate_limit.enabled explicit false not respected")
	}
}
