package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/friddle-self-recursive-agent/connectops-mail/mail"
	"github.com/friddle-self-recursive-agent/connectops-mail/schemelib"
	"gopkg.in/yaml.v3"
)

var envSource = regexp.MustCompile(`^env:[A-Za-z_][A-Za-z0-9_]*$`)

// loadProvider keeps the credential reference and its endpoint together.
// The connector resolves the secret only at send time.
func loadProvider(path string) (mail.Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return mail.Config{}, err
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	var doc schemelib.Provider
	if dec.Decode(&doc) != nil || dec.Decode(new(any)) != io.EOF || doc.Kind != "Provider" || doc.Spec.Kind != "email" {
		return mail.Config{}, fmt.Errorf("expected a single email Provider document")
	}
	source := doc.Spec.Auth.Secret.Source
	c := doc.Spec.Config
	if !envSource.MatchString(source) || strings.TrimSpace(c.Host) == "" || strings.TrimSpace(c.User) == "" || c.Port < 0 || c.Port > 65535 {
		return mail.Config{}, fmt.Errorf("invalid SMTP endpoint, user or environment reference")
	}
	return mail.Config{Host: c.Host, Port: c.Port, From: c.User, To: c.To, SecretSource: source}, nil
}
