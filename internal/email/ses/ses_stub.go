//go:build !ses

package ses

import (
	"errors"

	"github.com/arran4/goa4web/config"
	"github.com/arran4/goa4web/internal/email"
)

// Built indicates whether the SES provider is compiled in.
const Built = false

// Register registers an opt-in stub for the SES provider.
func Register(r *email.Registry) {
	r.RegisterProvider("ses", func(cfg *config.RuntimeConfig) (email.Provider, error) {
		return nil, errors.New(`email provider "ses" is not enabled in this build (rebuild with -tags ses)`)
	})
}
