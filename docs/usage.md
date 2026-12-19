# Using generated skills

PocKit generates generic offline skill skills, or packages them as a Pi extension.
Review generated files before installing. List accepted source-catalog kind
values with `pockit sources kinds` (`--json` emits a JSON array). Commands below
use `as-reviewer` as an example; omit `--skill` to include all skills.

## Plain skills

```sh
pockit skills generate --skill as-reviewer --out /private/skills
```

The output contains one directory per skill, with `SKILL.md`, offline source
references, provenance, and inert MCP connection suggestions. Generation uses
cached content only and may produce a partial result if sources are unavailable.

## Pi extension

```sh
pockit skills generate --skill as-reviewer --pi-extension --out /private/pockit-pi
pi install /private/pockit-pi
```

Reload Pi resources with `/reload` (or start a new session), then use
`/skill:as-reviewer`. Keep the output directory in place. Without `--out`, the
default is `~/.local/share/pockit/pi-package` (or under `$XDG_DATA_HOME`). Use
`--install` to install directly for the current user. Package names default to
`pockit-skills`, versions to `1.0.0`; updates generally require `--overwrite`.
See [Pi package versioning](reference.md#pi-package-versions).

## Bundle upstream Pi documentation

PocKit packages only sources you explicitly list and fetch. It does not crawl
repositories. See [repository documentation bundles](reference.md#repository-documentation-bundles).
