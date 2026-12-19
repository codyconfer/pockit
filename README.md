# PocKit

PocKit turns a source catalog and role definitions into compact, offline role
skills and Pi extensions. It is a single Go binary; generation uses cached
content and does not require Node.js, Python, or an external service.

## Quick start

Requires Go 1.26.5+ to build. Install with `go install github.com/codyconfer/pockit@latest`, or build from a checkout:

```sh
make build
./pockit validate
./pockit plan --role as-reviewer --json
# Review the plan before authorizing remote collection.
./pockit fetch --role as-reviewer
./pockit skills --role as-reviewer --out /private/skills
```

Only `fetch` accesses remote content. Generation is offline and may
produce a partial result when sources are missing or unsupported.

## Commands

```text
pockit config [--clear]
pockit config init [--overwrite] [--json]
pockit config schema [--out FILE] [--overwrite]
pockit sources
pockit roles list|get NAME|add NAME|update NAME|delete NAME
pockit pi plan [--out FILE] [--extension PACKAGE] [--skills BUNDLE]
pockit pi apply --plan FILE
pockit kinds [--json]
pockit validate|plan|fetch [--role NAME] [--json]
pockit skills [--role NAME] [--out DIR] [output options]
```

Omit `--role` to select all roles. Common options include `--cache DIR`,
`--json`, `--plain`, `--dry-run`, `--check`, and `--overwrite`. Use `--pi-extension` to package generated skills for Pi.

## Configuration

```sh
./pockit config init
./pockit config schema --out sources.schema.json
./pockit sources  # edit sources.json in $EDITOR
./pockit roles list
```

The source catalog is stored in `sources.json`; roles and Pi settings remain in
`config.json`. Existing `sources` entries in `config.json` are not migrated.

PocKit uses explicit input files first, then installed user config, then embedded
defaults. On Linux, user config is in `$XDG_CONFIG_HOME/pockit` or
`~/.config/pockit`.

## Documentation

- [Command reference, flags, configuration, and source behavior](docs/reference.md)
- [Host-specific plugin and skill usage](docs/usage.md)
- [Safety verification and limitations](docs/verification.md)
- [Historical output measurements](docs/skill-output-size.md)
- [Integration tests](integration/README.md)

## Development

`make check` runs formatting, vet, unit tests, and race tests. Run `make help` for
all targets. See [integration tests](integration/README.md) for container-based
host installation tests.

## License

PocKit is licensed under the [GNU General Public License v3.0](LICENSE).
