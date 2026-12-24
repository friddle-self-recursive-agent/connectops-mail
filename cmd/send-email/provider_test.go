package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadProvider(t *testing.T) {
	data, err := os.ReadFile("../../objects/providers/provider-mail.template.yaml")
	if err != nil {
		t.Fatal(err)
	}
	fixture := strings.NewReplacer("<SMTP_PASSWORD>", "MAIL_TEST_SECRET", "<SMTP_HOST>", "smtp.invalid", "<SMTP_USER>", "from@example.invalid", "<收件人清单>", "to@example.invalid").Replace(string(data))
	path := filepath.Join(t.TempDir(), "provider.yaml")
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(fixture)
	t.Setenv("MAIL_TEST_SECRET", "unused")
	cfg, err := loadProvider(path)
	if err != nil || cfg.Secret != "" || cfg.SecretSource != "env:MAIL_TEST_SECRET" || cfg.Host != "smtp.invalid" || cfg.Port != 465 || cfg.From != "from@example.invalid" || len(cfg.To) != 1 || cfg.To[0] != "to@example.invalid" || cfg.Plain {
		t.Fatalf("provider mapping failed: %v", err)
	}
	for _, bad := range []string{strings.Replace(fixture, "\n  kind: email", "\n  kind: other", 1), strings.Replace(fixture, "env:MAIL_TEST_SECRET", "plain-value", 1), fixture + "\n---\n" + fixture} {
		write(bad)
		if _, err := loadProvider(path); err == nil || strings.Contains(err.Error(), "plain-value") {
			t.Fatal("invalid provider must fail without echoing data")
		}
	}
}
