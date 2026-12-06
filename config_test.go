package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestGetSecretFromEnvOrFileFromEnv(t *testing.T) {
	viper.Reset()
	viper.Set("unifi_pass", "from-env")

	secret, err := getSecretFromEnvOrFile("unifi_pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if secret != "from-env" {
		t.Fatalf("unexpected secret %q", secret)
	}
}

func TestGetSecretFromEnvOrFileFromFile(t *testing.T) {
	viper.Reset()
	secretFile := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secretFile, []byte("from-file\n"), 0o600); err != nil {
		t.Fatalf("failed to write secret file: %v", err)
	}
	viper.Set("unifi_pass_file", secretFile)

	secret, err := getSecretFromEnvOrFile("unifi_pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if secret != "from-file" {
		t.Fatalf("unexpected secret %q", secret)
	}
}

func TestGetSecretFromEnvOrFileRejectsBothSet(t *testing.T) {
	viper.Reset()
	secretFile := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secretFile, []byte("from-file"), 0o600); err != nil {
		t.Fatalf("failed to write secret file: %v", err)
	}
	viper.Set("unifi_pass", "from-env")
	viper.Set("unifi_pass_file", secretFile)

	_, err := getSecretFromEnvOrFile("unifi_pass")
	if err == nil {
		t.Fatal("expected error when both secret env and *_FILE are set")
	}
}

func TestGetSecretFromEnvOrFileRejectsEmptyFile(t *testing.T) {
	viper.Reset()
	secretFile := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secretFile, []byte("\n"), 0o600); err != nil {
		t.Fatalf("failed to write secret file: %v", err)
	}
	viper.Set("unifi_pass_file", secretFile)

	_, err := getSecretFromEnvOrFile("unifi_pass")
	if err == nil {
		t.Fatal("expected error for empty secret file")
	}
}
