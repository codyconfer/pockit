# Verification

The current implementation supports generic offline skill skills and Pi extension
packages.

Run the standard checks with:

```sh
make check
```

This includes formatting, `go vet ./...`, tests, and race tests. These checks do
not fetch production sources or require credentials. The optional Pi real-host
integration test runs with:

```sh
make test-integration
```

It builds a pinned container, installs and upgrades a generated Pi package, and
checks discovery and artifact integrity. See [integration details](../integration/README.md).

Source fetching is explicit and separately bounded by the implementation's
network policy. See the [reference](reference.md#authentication-network-policy-and-private-cache)
for policy and known limitations.
