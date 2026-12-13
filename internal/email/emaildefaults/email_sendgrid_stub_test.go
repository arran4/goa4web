//go:build !sendgrid

package emaildefaults_test

import (
	"strings"
	"testing"

	"github.com/arran4/goa4web/config"
	"github.com/arran4/goa4web/internal/email"
	"github.com/arran4/goa4web/internal/email/emaildefaults"
)

func TestGetEmailProviderSendGridDisabledByDefault(t *testing.T) {
	reg := email.NewRegistry()
	emaildefaults.Register(reg)

	p, err := reg.ProviderFromConfig(&config.RuntimeConfig{EmailProvider: "sendgrid", EmailSendGridKey: "SG.test"})
	if err == nil {
		t.Fatal("expected clear error when sendgrid is requested without -tags sendgrid")
	}
	if p != nil {
		t.Fatalf("expected nil provider when sendgrid is unavailable, got %#v", p)
	}
	if !strings.Contains(err.Error(), "-tags sendgrid") {
		t.Fatalf("error %q should mention -tags sendgrid opt-in build flag", err.Error())
	}
}
