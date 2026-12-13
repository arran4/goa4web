# internal/email/sendgrid

## Purpose

Package `sendgrid` provides an opt-in email backend using the SendGrid API.
Normal, GoReleaser, and Docker builds exclude SendGrid by default; build with
`-tags sendgrid` for the real provider. Without that tag, registration installs
a stub whose `ProviderFromConfig` call fails immediately with an error
explaining that `-tags sendgrid` is required.

On-demand tests: `go test -tags 'nosqlite,sendgrid' ./internal/email/...`.

## Why It Exists

To provide a unified interface for sending emails, hiding the complexity of connecting to SES, SMTP, or Sendgrid from the rest of the app.

## What It Allows

It allows developers to call `emailService.Send()` without caring how the email actually traverses the internet. It also enables easy mocking of emails during unit tests.

## Structure and Components

The primary files and their general responsibilities include:

- `sendgrid.go`
- `sendgrid_stub.go`

### Exported Types and Interfaces

- **`Provider`**:
  - Methods: `Send`, `TestConfig`

### Exported Functions

- `Register`
- `Register`

## Usage Examples

To utilize the features provided by this package, import it into your Go files using:

```go
import "github.com/arran4/goa4web/internal/email/sendgrid"
```

## Limitations and Constraints

- **Internal Dependencies**: Specific limitations depend on the internal implementations of the exposed functions. Agents should not modify core interfaces without strictly considering downstream dependencies within the Goa4Web repository.
