//go:build !ses

package emaildefaults_test

import (
	"strings"
	"testing"

	"github.com/arran4/goa4web/config"
	"github.com/arran4/goa4web/internal/email"
	"github.com/arran4/goa4web/internal/email/emaildefaults"
)

func TestGetEmailProviderSESDisabledByDefault(t *testing.T) {
	reg := email.NewRegistry()
	emaildefaults.Register(reg)

	p, err := reg.ProviderFromConfig(&config.RuntimeConfig{EmailProvider: "ses", EmailAWSRegion: "us-east-1"})
	if err == nil {
		t.Fatal("expected clear error when ses is requested without -tags ses")
	}
	if p != nil {
		t.Fatalf("expected nil provider when ses is unavailable, got %#v", p)
	}
	if !strings.Contains(err.Error(), "-tags ses") {
		t.Fatalf("error %q should mention -tags ses opt-in build flag", err.Error())
	}
}
