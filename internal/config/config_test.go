package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadAndPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	want := File{CurrentProfile: "prod", Profiles: map[string]Profile{"prod": {Server: "https://dns.example", TokenEnv: "TOKEN"}}}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.CurrentProfile != want.CurrentProfile || got.Profiles["prod"].Server != want.Profiles["prod"].Server {
		t.Fatalf("unexpected config: %#v", got)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o", info.Mode().Perm())
	}
}

func TestResolveTokenPrefersEnvironment(t *testing.T) {
	t.Setenv("TECHNITIUM_TEST_TOKEN", "from-env")
	got, err := ResolveToken(Profile{Token: "inline", TokenEnv: "TECHNITIUM_TEST_TOKEN"})
	if err != nil || got != "from-env" {
		t.Fatalf("got %q, %v", got, err)
	}
}
