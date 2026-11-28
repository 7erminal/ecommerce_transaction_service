# go-common (local extraction candidate)

This directory is a separate Go module with module path
`github.com/msys/go-common`; it has no dependency on the gateway module and can
be moved into its own repository without changing imports. It is temporarily
stored **inside this checkout** so that it is included in the branch and build
context; it is not yet published or consumed by the gateway. Move it to a
sibling checkout or private repository when available.

The `trace` package accepts only ASCII letters, digits, `_`, and `-` in IDs of
8–64 bytes. `FromHeaders` generates a v4 request ID when necessary and defaults
the trace ID to the request ID. It rejects multiple values. Call `With` with
these validated IDs and use `Forward` to replace all three outbound headers;
`StripInternal` is separate, and must be applied *before* the gateway adds
trusted internal headers such as the refresh token. The helpers do not configure
a logger, set response headers, implement trusted proxies, or make an HTTP call.
They must be integrated by the gateway; the module alone is not end-to-end tracing.

## Moving to a private repository

1. Copy this directory to the root of the private `github.com/msys/go-common`
   repository and run `go test ./...` there with Go 1.22+.
2. Tag the chosen commit `v0.1.0` and push that tag through the private
   repository's normal release process. No tag has been created here.
3. Set `GOPRIVATE=github.com/msys/go-common` in developer and CI environments;
   configure normal noninteractive private-repository authentication outside
   source control. CI must have access to that repository and tag.
4. In the gateway, require `github.com/msys/go-common v0.1.0`, import
   `github.com/msys/go-common/trace`, and remove the temporary local replacement
   if one was added. CI and Docker need Go 1.22+ and either repository access or
   the checked-out replacement directory copied into the build context before
   `go mod download`.

For local development, a gateway `go.mod` can temporarily use:

```go
require github.com/msys/go-common v0.1.0
replace github.com/msys/go-common => ./shared/go-common
```

Alternatively, place the two modules in sibling directories and use a local
`go.work` containing `use ./ecommerce_gateway` and `use ./go-common`. Do not
commit machine-specific absolute paths. If using Docker, a sibling outside the
build context is inaccessible unless the context or Dockerfile is adjusted.
