package config

import "testing"

func TestValidateRejectsPublicDisableLogin(t *testing.T) {
	cfg := Config{AppAddr: "0.0.0.0:8080", AppDisableLogin: true}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error when APP_DISABLE_LOGIN=true on non-loopback address")
	}
}

func TestValidateAllowsLoopbackDisableLogin(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:8080", "localhost:9000", "[::1]:8080"} {
		cfg := Config{AppAddr: addr, AppDisableLogin: true}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected loopback addr %q to be valid, got %v", addr, err)
		}
	}
}
