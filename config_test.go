package main

import (
	"path/filepath"
	"testing"
)

func TestConfigDefaultsAndExplicitValues(t *testing.T) {
	for _, key := range []string{"APP_ADDR", "APP_NAME", "APP_DATA_DIR", "APP_TOKEN_FILE"} {
		t.Setenv(key, "")
	}
	cfg, err := loadConfig()
	if err != nil || cfg.Addr != "127.0.0.1:19080" || cfg.Name != "local-notes" || !filepath.IsAbs(cfg.DataDir) {
		t.Fatalf("default config=%+v err=%v", cfg, err)
	}
	t.Setenv("APP_ADDR", "0.0.0.0:0")
	t.Setenv("APP_NAME", "practice")
	t.Setenv("APP_DATA_DIR", "other-data")
	cfg, err = loadConfig()
	if err != nil || cfg.Name != "practice" || filepath.Base(cfg.DataDir) != "other-data" {
		t.Fatalf("explicit config=%+v err=%v", cfg, err)
	}
}

func TestInvalidListenConfiguration(t *testing.T) {
	for _, address := range []string{"localhost:19080", "127.0.0.1", "127.0.0.1:abc", "127.0.0.1:-1", "127.0.0.1:65536"} {
		t.Setenv("APP_ADDR", address)
		if _, err := loadConfig(); err == nil {
			t.Fatalf("accepted invalid address %q", address)
		}
	}
}
