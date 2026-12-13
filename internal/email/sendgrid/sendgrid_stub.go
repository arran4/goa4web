//go:build !sendgrid

package sendgrid

import (
	"errors"

	"github.com/arran4/goa4web/config"
	"github.com/arran4/goa4web/internal/email"
)

// Built indicates whether the SendGrid provider is compiled in.
const Built = false

// Register registers an opt-in stub for the SendGrid provider.
func Register(r *email.Registry) {
	r.RegisterProvider("sendgrid", func(cfg *config.RuntimeConfig) (email.Provider, error) {
		return nil, errors.New(`email provider "sendgrid" is not enabled in this build (rebuild with -tags sendgrid)`)
	})
}
