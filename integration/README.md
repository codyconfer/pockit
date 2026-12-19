# Pi package integration

Run `make test-integration` from the repository root. You need Docker with
Linux/amd64 support; other hosts may use emulation. Tests use an isolated HOME,
no API keys, and run the generated package checks with networking disabled.

The container build runs formatting checks, `go vet ./...`, `go test ./...`, and
`go test -race ./...`, then compiles the tagged integration test. Ordinary
`go test ./...` does not require Pi installed.

The Pi integration test generates a package from an explicit two-skill catalog
and verified local cache fixture, installs it, upgrades it, and checks discovery,
manifest metadata, source bytes, deterministic `--check`, and overwrite refusal.
It does not fetch sources or execute scripts. The test does not cover model
invocation.

`integration/Dockerfile` pins Pi 1.5.0 by default; `PI_VERSION` is a build arg.
`.github/workflows/package-integration.yml` runs the test on pull requests,
pushes to `main`, and manual dispatch. It passes no credentials into the
container.
