package config

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestInitNativeCreatesUsableConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	keyPath := filepath.Join(dir, "secret.key")
	t.Setenv("EXPENSOR_CONFIG_FILE", configPath)
	t.Setenv("EXPENSOR_SQLITE_PATH", filepath.Join(dir, "expensor.db"))

	for _, preexisting := range []bool{false, true} {
		if err := InitNative(); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Security.SecretKeyFile != keyPath || len(cfg.Security.SecretKey) != 32 {
			t.Fatal("generated configuration did not load the key")
		}
		if !preexisting {
			// A user edit should survive initialization.
			file, err := os.OpenFile(configPath, os.O_WRONLY|os.O_APPEND, 0)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := file.WriteString("\n# keep this comment\n"); err != nil {
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
	configBefore, err := os.ReadFile(configPath)
	if err != nil || !bytes.Contains(configBefore, []byte("# keep this comment")) {
		t.Fatal("initialization replaced an edited configuration")
	}
	keyBefore, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(configPath); err != nil {
		t.Fatal(err)
	}
	if err := InitNative(); err != nil {
		t.Fatal(err)
	}
	keyAfter, err := os.ReadFile(keyPath)
	if err != nil || !bytes.Equal(keyBefore, keyAfter) {
		t.Fatal("initialization replaced the existing key")
	}
}
