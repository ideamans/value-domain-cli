package config

import (
	"strings"
	"testing"
)

func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, n := range append(KeyEnvNames, ProfileEnvName, APIBaseEnvName) {
		t.Setenv(n, "")
	}
}

func TestResolveNothingConfigured(t *testing.T) {
	isolate(t)
	_, err := Resolve("", "")
	if err == nil || !strings.Contains(err.Error(), "VALUE_DOMAIN_API_KEY") {
		t.Fatalf("want a message naming the env var, got %v", err)
	}
}

func TestResolveOrder(t *testing.T) {
	isolate(t)
	cfg, _ := Load()
	cfg.Profiles["client-a"] = Profile{}
	cfg.DefaultProfile = "client-a"
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if err := SetKey("client-a", "profile-key"); err != nil {
		t.Fatal(err)
	}

	c, _ := Resolve("", "")
	if c.Source != "profile:client-a" {
		t.Errorf("default profile: got %s", c.Source)
	}

	t.Setenv("VALUE_DOMAIN_API_KEY", "env-key")
	c, _ = Resolve("", "")
	if c.Source != "env:VALUE_DOMAIN_API_KEY" {
		t.Errorf("env should beat default_profile: got %s", c.Source)
	}

	c, _ = Resolve("", "client-a")
	if c.Source != "profile:client-a" || c.APIKey != "profile-key" {
		t.Errorf("explicit profile should beat env: got %s", c.Source)
	}

	c, _ = Resolve("flag-key", "client-a")
	if c.Source != "flag" {
		t.Errorf("flag should win: got %s", c.Source)
	}

	if _, err := Resolve("", "nope"); err == nil {
		t.Error("unknown profile must fail")
	}
}

func TestAliasEnv(t *testing.T) {
	isolate(t)
	t.Setenv("VD_API_KEY", "alias")
	c, err := Resolve("", "")
	if err != nil || c.Source != "env:VD_API_KEY" {
		t.Fatalf("alias: %v %v", c, err)
	}
}
