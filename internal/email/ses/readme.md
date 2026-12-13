# AWS SES email provider

SES is an opt-in email backend registered into an `email.Registry`. Normal,
GoReleaser, and Docker builds exclude SES by default; build with `-tags ses` (or
`--build-arg GO_BUILD_TAGS=ses` for Docker) for the AWS implementation. Without
that tag, registration installs a stub whose `ProviderFromConfig` call fails
immediately with an error explaining that `-tags ses` is required.

On-demand tests:

```bash
go test -tags 'nosqlite,ses' ./internal/email/...
```

```go
registry := email.NewRegistry()
ses.Register(registry)
provider, err := registry.ProviderFromConfig(cfg) // cfg.EmailProvider == "ses"
if err != nil { return err }
err = provider.Send(ctx, mail.Address{Address: recipient}, rawRFC822Message)
```

Configuration supplies the AWS region and sender address; the AWS SDK resolves
credentials using its normal credential chain. `Send` expects a complete raw
RFC 822 message and does not build headers or MIME bodies.
