# PocKit

PocKit turns a source catalog and skill definitions into compact, offline skill
skills and Pi extensions. It is a single Go binary; generation uses cached
content and does not require Node.js, Python, or an external service.

## Quick start

Requires Go 1.26.5+ to build. Install with `go install github.com/codyconfer/pockit@latest`, or build from a checkout:

```sh
make build
./pockit sources validate
./pockit sources plan --skill as-reviewer --json
# Review the plan before authorizing remote collection.
./pockit fetch --skill as-reviewer
./pockit skills generate --skill as-reviewer --out /private/skills
```

Only `fetch` accesses remote content. Generation is offline and may
produce a partial result when sources are missing or unsupported.

## Commands

```text
pockit config [--clear]
pockit config pi  # edit pi.json in $EDITOR
pockit config init [--overwrite] [--json]
pockit config schema [--out FILE] [--overwrite]
pockit sources
pockit skills  # edit skills.json in $EDITOR
pockit skills list|get NAME|add NAME|update NAME|delete NAME
pockit setup pi plan [--out FILE] [--extension PACKAGE] [--skills BUNDLE]
pockit setup pi apply --plan FILE
pockit sources kinds [--json]
pockit sources validate|plan; pockit fetch [--skill NAME] [--json]
pockit skills generate [--skill NAME] [--out DIR] [output options]
```

Omit `--skill` to select all skills. Common options include `--cache DIR`,
`--json`, `--plain`, `--dry-run`, `--check`, and `--overwrite`. Use `--pi-extension` to package generated skills for Pi.

## Configuration

```sh
./pockit config init
./pockit config schema --out sources.schema.json
./pockit sources  # edit sources.json in $EDITOR
./pockit skills list
```

The source catalog is stored in `sources.json`, skill inheritance in
`skills.json`, and Pi settings in `pi.json`. Existing `sources` entries in
`config.json` are not migrated.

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
