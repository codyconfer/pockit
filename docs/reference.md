# PocKit reference

[Quick start](../README.md) · [Safety evidence](verification.md) ·
[Historical output measurements](skill-output-size.md)

```text
Catalog + inheritance → validate → resolve plan → explicit fetch → private cache
                                      └──────────────────────────────┤
                                                        offline generation
                                                                 ↓
                                      skill skills / Pi package
```

## Build and development

You need Go 1.26.5+ to build PocKit. The binary includes the catalog, Draft
2020-12 schema, and inheritance graph, so you can run it outside the checkout.
It needs no Node.js, Python, agent installation, or external service.

```sh
go mod download
go build -trimpath -buildvcs=false -ldflags=-buildid= -o /tmp/pockit .
cd /tmp
./pockit sources validate --json
./pockit sources plan --skill as-reviewer --json
```

| Make target | Action |
| --- | --- |
| `make` / `make build` | Build `./pockit` with the flags above |
| `make install` | Native binary to `~/.local/bin`; override `BINDIR` or `PREFIX` |
| `make deps` | Download dependencies |
| `make test` / `make test-race` | Tests / race tests (race detector requires CGO) |
| `make vet` / `make fmt` | Static checks / format Go sources |
| `make check` | Check formatting, vet, tests, and race tests |
| `make clean` / `make help` | Remove binary / list targets |

`go.mod` pins dependencies, including jsonschema/v6 v6.0.3 and yaml.v3 v3.0.1.
The bundled `data/sources.json` and `data/sources.schema.json` preserve the supplied
inputs. They contain URLs and annotations, with no fetched private documents or
credentials.

## Commands and flags

Flags follow the command. Omit `--skill` to select all skills.

| Command | Action |
| --- | --- |
| `skills` | Open private `skills.json` in `$EDITOR` |
| `skills list|get NAME|add NAME|update NAME|delete NAME` | Manage skill inheritance stored in `skills.json`; `add` and `update` accept `--parents P1,P2` |
| `config pi` | Open `pi.json` in `$EDITOR` |
| `config init` | Install bundled skills and Pi settings |
| `config schema [--out FILE]` | Export source-catalog schema |
| `sources` | Open `sources.json` in `$EDITOR` |
| `sources kinds` | List supported catalog `kind` values (`--json` for JSON) |
| `sources validate` | Validate the whole input, regardless of selected skill |
| `sources plan --json` | Inspect resolved mappings and cache state |
| `fetch` | Explicitly authorize supported remote collection |
| `skills generate` | Generate from cached content only |

| Flags | Scope and behavior |
| --- | --- |
| `--catalog FILE` / `--sources FILE` | Catalog override (aliases) |
| `--inheritance FILE` / `--skills FILE` | Skill graph override (aliases) |
| `--schema FILE`, `--skill NAME`, `--cache DIR` | Schema, selected skill, private cache |
| `--json`, `--plain` | Full JSON report / plain text without panels or cursor controls |
| `--refresh` | Fetch: recollect successful cached URLs |
| `--concurrency N` | Fetch: 1 to 8 workers, default 8 |
| `--timeout DURATION` | Fetch: positive per-request timeout, default `30s` |
| `--max-bytes N` | Fetch: positive per-response limit, default `8388608` (8 MiB) |
| `--out DIR` | Generation destination; required for `--check` |
| `--dry-run` | Preview generation without writes; may return 4 for incomplete output |
| `--overwrite` | Permit replacement of regular generated artifacts |
| `--check` | Offline comparison without writes; incompatible with `--dry-run` or `--overwrite` |
| `--pi-extension` | Include a Pi extension package |
| `--install` | Install the generated Pi package for the current user; requires `--pi-extension`, forbids `--dry-run` / `--check` |
| `--package-name NAME`, `--package-version SEMVER` | Package identity; require `--pi-extension` |

Fetch limits apply per request; workers can run concurrently. You can build and
test PocKit without fetching production sources.

### Configuration and validation

For normal commands, PocKit reads the catalog from sibling `sources.json`, skill inheritance from `skills.json`, and Pi settings from `pi.json`. Explicit input flags override their corresponding file; each missing file falls back to its embedded default. Legacy `sources` in `config.json` is ignored. The schema remains embedded unless provided explicitly.

`skills.json` contains the top-level inheritance graph, for example:
```json
{ "humanize": [] }
```

`pi.json` contains:
```json
{
  "extensions": ["npm:example-extension"],
  "skills": "/private/generated-pi-skills"
}
```

| Operation | Contract |
| --- | --- |
| Installed config | OS user config directory under `pockit`; Linux: `$XDG_CONFIG_HOME/pockit` or `~/.config/pockit` |
| Invalid/unreadable installed file | Error, never silent fallback |
| `config` | Open private `config.json` in `$EDITOR`, creating it from bundled defaults if missing |
| `sources` | Open private `sources.json` in `$EDITOR`, creating it from bundled sources if missing; no clear/reset option |
| `skills` | Open private `skills.json` in `$EDITOR`, creating it from bundled defaults if missing |
| `config pi` | Open private `pi.json` in `$EDITOR`, creating it from bundled defaults if missing |
| `config --clear` | Restore bundled defaults in `config.json`, `skills.json`, and `pi.json` |
| `config init` | Create private `config.json`, `skills.json`, and `pi.json`; `--json` reports their paths |
| `config init --overwrite` | Reset all three files to bundled defaults |
| `config schema` | Raw JSON stdout, or `--out FILE`; works even with invalid installed config |
| Config file writes | Refuse existing files without `--overwrite`; refuse symlinks/nonregular destinations; atomic per file, not across both files |
| `setup pi plan` / `setup pi apply --plan FILE` | Plan then perform a guarded full `~/.pi` removal, reinstall Pi, then configured packages |

Custom skills normally need a matching graph; a skill with no parents uses
`{"my-skill": []}`. The exported schema describes sources, not inheritance.

The optional `pi` section configures extensions and an optional generated skills package for the destructive reset workflow. Repeated `--extension PACKAGE` flags on `pockit setup pi plan` replace the configured extension list; `--skills PATH` overrides the configured skills path. The reset plan records a full `.pi` tree fingerprint, package selections, and a fixed Pi `@latest` npm package. Apply prompts for the literal `RESET` only if the tree differs from the plan, rechecks before deleting, then removes all of `.pi`, installs Pi with npm scripts disabled, and installs configured extensions and skills with `pi install`. Review the plan and make sure selected packages and the skill path are trusted; the reset is destructive, and a failure after removal can leave Pi partially reinstalled.

Validation rejects external schema references without making network requests.
It also rejects unknown skills or parents, cycles, duplicate parents, malformed
formats, and duplicate nonempty URLs within a skill. Empty URLs and extensible
kinds stay visible even when PocKit cannot fetch them.

### Exit statuses and writes

| Code | Meaning |
| --- | --- |
| 0 | Complete success or help |
| 2 | Invalid command, input, options, or skill |
| 3 | Refused overwrite or unsafe output path |
| 4 | Partial fetch/generation, stale `--check`, cancellation, installation or I/O failure |

A run that exits with code 4 may still leave useful artifacts or successful cache
entries. Generation never fetches missing cache content. To replace existing
artifacts, pass `--overwrite`. Each file write is atomic; updating the directory
tree is not a single transaction. If you cancel, completed artifacts may remain.
PocKit does not delete unrelated or obsolete files.

## Skills, provenance, and dispositions

`data/skills.json` maps each skill to its parents. In the bundled graph,
`as-grafana-engineer` has no parents and `as-reviewer` inherits from it. Custom
inputs can define other skills. Inheritance shares references, but grants no
credentials, permissions, or operational authority. It also does not tell you
whether annotations are still current.

PocKit groups identical URLs deterministically and keeps every direct and
inherited context: the selected skill, origin/index, graph path, and annotations,
including conflicts. Missing URLs get distinct origin/index identities. IDs are
full SHA-256 identity hashes. Plans keep mappings and cache state for every
context, including unknown metadata fields and explicit nulls.

| Kind | Action |
| --- | --- |
| `gh_file_md`, `markdown` | Fetch original Markdown; package a reference |
| `html`, `docs_grafana`, `text`, `json` | Fetch one document; package locally |
| `gh_script` | Fetch and package original script; never execute |
| `mcp_grafana`, `mcp_endpoint` | Inert connection fragment; never contact endpoint |
| `gh_repository`, `gh_directory`, `gh_issue`, `gh_issues`, `gh_labels`, `gh_project`, `gh_pull_request`, `gh_workflow` | Pointer only; no cloning, enumeration, execution, or fetching |
| `slack`, `docs_google`, `docs_google_sheet`, `grafana_dashboard`, `grafana_irm`, `argo_rollout` | Pointer only; no live or fabricated data |
| Empty URL | Missing; incomplete disposition |
| Unknown kind | Unsupported; no implied execution or capability |

A shared URL can have several actions and annotations. PocKit keeps all contexts
even when they share source bytes. Pointers and endpoint fragments describe the
sources without opening live connections.

## Authentication, network policy, and private cache

### Credentials and fetching

PocKit checks `GITHUB_TOKEN` first, then `GH_TOKEN`, then an existing GitHub CLI
login. Use a least-privilege read token. `gh` is optional with a token environment
variable; otherwise authenticate with `gh auth login`.

| Boundary | Policy |
| --- | --- |
| CLI credential helper | `gh auth token --hostname github.com`, once, noninteractive, five-second timeout; only for explicit uncached GitHub fetches; failure falls back to unauthenticated requests |
| Secret handling | No credential flag; never put tokens in command lines, URLs, catalog context, or committed files. Reject URL userinfo and common credential query parameters before diagnostics |
| GitHub blob URLs | Translate `https://github.com/OWNER/REPO/blob/REF/PATH` Markdown/scripts to contents API raw media; only `api.github.com` receives tokens |
| GitHub refs | One URL segment; slash-containing branches need an unambiguous commit SHA or directly readable HTTPS Markdown URL |
| Other GitHub shapes | Refuse unsupported shapes and rendered Markdown HTML |
| Network | HTTPS port 443 only; reject localhost and private/link-local/reserved/transition IP ranges; validate all DNS answers and dial a validated IP without re-resolving |
| Redirects | At most five, same-origin only; revalidate every target |
| Proxies | Ignore environment HTTP proxies |
| Media | Accept text, JSON, GitHub raw media; scripts also allow shell/JavaScript media; bounded body reads |
| Failures | 401/403, non-200, timeout, oversize/binary, policy refusal, detected login page, or cache failure never count as content success |

Login detection uses heuristics and cannot prove access. Keep a host egress
policy in place alongside PocKit's network protections. PocKit treats source
files as data: it does not execute fetched code or follow source `SKILL.md`
instructions.

PocKit attempts each URL once per collection, even if it fails. Skills share
successful cache entries. Reports include outcomes, identities, and provenance,
but no tokens, authorization headers, or remote error bodies. A failed refresh
is still reported as a failure; earlier content-addressed bytes may remain until
you remove them manually.

### Cache storage

| Property | Contract |
| --- | --- |
| Default | `os.UserCacheDir()/pockit`; Linux: `$XDG_CACHE_HOME/pockit` or `$HOME/.cache/pockit` |
| Override | `--cache DIR`; paths inside Git checkouts or Go modules are refused |
| Permissions | Directories 0700, new files 0600; existing roots must already be private |
| Integrity | Verify content identity on reads and content-addressed reuse; refuse corruption |
| Filesystem safety | Reject traversal/symlink escapes; publish atomically |
| Privacy | Cache and generated content are unencrypted; use trusted private storage and never commit private bundles |
| Removal | Inspect the chosen path, then manually remove that `pockit` cache directory |

Digest checks detect corruption, not malicious replacement by the same OS user.

## Pi extension output

`--pi-extension` adds `package.json`, `index.ts`, `CHANGELOG.md`, and an installation
`README.md`. The extension registers selected skills through Pi resource
discovery without activating endpoints or executing downloaded code. You need
Pi to use the package, but PocKit itself does not need Node.js.

```sh
pockit skills generate --skill as-reviewer --out /private/pockit-pi --pi-extension
# Review extension and private reference data before installation.
pi install /private/pockit-pi
```

Reload resources with `/reload` or start a session, then use `/skill:as-reviewer`.
No npm install or build is needed. Keep the directory because Pi references it
in place. For a project-only installation, run
`pi install --local /absolute/path/to/package`; this requires project trust.

| Mode | Destination / behavior |
| --- | --- |
| Pi, no `--out` | Stable `~/.local/share/pockit/pi-package`, or absolute `$XDG_DATA_HOME/pockit/pi-package` |
| Standalone, no `--out` | `./skills` in the current directory |
| Explicit `--out DIR` | Overrides either default |
| Repeated generation | Requires `--overwrite`; the registered list is replaced with the selected skills |
| `--install` | Requires Pi on `PATH`; runs `pi install` with absolute output path after all artifacts are written |
| Install failure | Exit 4; generated files remain; Pi stdout/stderr go to stderr to preserve JSON stdout |

```sh
# Generate and install at the stable path.
pockit skills generate --skill as-reviewer --pi-extension --install
# Update the same package.
pockit skills generate --skill as-reviewer --pi-extension --install --overwrite --package-version 1.1.0
```

PocKit runs installation only when you pass `--install`. If all package files
were written, you can still install the package when some mappings are unavailable
(exit 4). Its manifests record those limitations. Dry runs, refusals, and
interrupted writes do not report the package as ready to install. After successful
writes, JSON includes `installation.command` and `installation.note`, and stderr
shows the instructions.

### Pi package versions

| Option / field | Contract |
| --- | --- |
| `--package-name NAME` | Default `pockit-skills`; lowercase npm-style or scoped name, maximum 214 characters; does not rename skills or change output path |
| `--package-version SEMVER` | Default `1.0.0`; SemVer 2.0.0 without leading `v`, e.g. `1.2.3`, `2.0.0-rc.1`, `1.2.3+build.2` |
| Version choice | Patch for fixes, minor for compatible additions, major for breaking changes; never auto-bumped |
| `--check` | Supply the same version to check a released snapshot |
| Changelog | `pi.changelogPath`, `## [VERSION]` headings; current snapshot only, not cumulative history |
| Pi notification | May show a new entry on a fresh launch after version increase; first launch only records the version |
| Fingerprint | Includes version/changelog bytes; report and bundle-state schema versions remain `1` |

Pi identifies local packages by absolute path. Changing a name or version leaves
duplicate installations in place, so update the same directory and choose distinct
output paths for separate packages. To migrate, check `pi list`, remove redundant
entries with `pi remove <old-path>` (`--local` for project entries), install the
stable package, and reload. PocKit does not remove installations or edit Pi settings.

## Standalone skills and existing MCP endpoints

### Artifacts and source loading

```text
bundle-state.json               # artifact digests + aggregate fingerprint
ROLE/
├── SKILL.md                    # compact loading guide + labeled local links
├── sources.json                # source contexts + local-bundle plan mappings
├── mcp-servers.json             # inert endpoint fragments
├── bundle-index.json            # URLs, link bases, MIME, content hashes, local_paths
├── references/FULL_SHA256.md    # cached Markdown
├── documents/FULL_SHA256.EXT    # cached documents
└── scripts/
    ├── FULL_SHA256.EXT          # original script snapshots
    └── README.md               # prerequisites, when scripts are present
```

- Each selected skill gets its own copies of inherited sources, so you do not
  need a separate base skill. Omit `--skill` to generate all configured wrappers.
- `SKILL.md` links use readable catalog labels, falling back to URLs, and are
  sorted by source ID. Read only references relevant to your task. Larger source
  files do not enlarge the wrapper; adding sources adds links.
- Source bodies stay in separate files with their original bytes preserved. They
  are never inlined or summarized.
  `skill_document` goes to `documents/` with MIME-derived `.md`, `.html`, `.json`,
  `.txt`, or unknown `.bin`; no decoding or rewriting.
- PocKit validates source `SKILL.md` name and description metadata without
  repairing it. Original frontmatter stays in the reference and never replaces
  the generated wrapper. Wrappers include valid metadata, discovery information,
  provenance, and warnings about untrusted sources and lack of authority.
- Identical cached inputs yield identical sorted artifact bytes, without generated
  timestamps. Manifests include missing/failed contexts. Unavailable sources and
  pointers have empty `local_paths`; indexes do not advertise `inline_anchor`.
- Source IDs hash URL/identity; `content_sha256` hashes verified cached bytes.

PocKit leaves original relative links unchanged. Resolve them against
`relative_link_base_url` in `bundle-index.json`, not the hashed filename. Strip
fragments for lookup, but keep them for navigation. If no local path is packaged,
the link points upstream only. PocKit does not recursively fetch linked pages,
templates, images, or repository dependencies. Fetching additional content
requires separate authorization.

Bundled scripts are snapshots, so do not assume they can run on their own.
Inspect them, use an authorized source checkout with the original
repository-relative paths and dependencies, and obtain explicit operational
authorization. Changing the working directory will not fix a script that derives
its root from its own location. Generation does not execute scripts, install
dependencies, authenticate, or retrieve secrets.

### Offline update checks

```sh
pockit skills generate --out /private/skills --check --json
# Review changes, then explicitly rebuild.
pockit skills generate --out /private/skills --overwrite --json
```

`bundle-state.json` records SHA-256 digests of expected artifacts and an aggregate
fingerprint, excluding the state file itself. Checks compare the expected bytes
with files on disk, rather than relying on saved state alone.

| Check property | Behavior |
| --- | --- |
| JSON | `fingerprint`, `needs_rebuild`, `changed` paths |
| Rebuild triggers | Missing/modified output, changed cache bytes, provenance, skills/options, or generator output |
| Required options | Explicit `--out`; same skills, host output flag, package name, and version as generation |
| Writes | None; no overwrite permission needed |
| Exit 4 | Stale output or unavailable mappings; distinguish via `needs_rebuild` and `results` |
| Excluded | Unknown/obsolete files, irrelevant raw-input formatting, unused cache entries, unseen upstream edits |

For remote freshness, explicitly run `fetch --refresh` first. Checks
never fetch or delete obsolete files.

### MCP fragments

`mcp-servers.json` uses VS Code's fragment shape:

```json
{"servers":{"source-FULL_SHA256":{"type":"http","url":"https://example.com/mcp"}}}
```

These fragments are inactive suggestions. PocKit does not install them, send
endpoint credentials, verify availability, connect, or act as a proxy. Check
client compatibility and authentication before copying them.

## JSON compatibility changes

The former `mcp serve`, stdio protocol, and MCP SDK are removed. Use plans,
generation reports, and bundle files; external endpoint fragments remain inert.

| Previous action/output | Current action/output |
| --- | --- |
| `mcp_document` | `skill_document` |
| `pockit://sources/ID` | `ROLE/sources.json`; find pointer/missing/unsupported entry by ID |
| `pockit://documents/ID` | `ROLE/bundle-index.json`; find ID's `local_paths` (extension depends on cached MIME) |
| Markdown/script paths | Unchanged: `ROLE/references/ID.md`, `ROLE/scripts/ID.EXT` |
| `mcp_connection`, `ROLE/mcp-servers.json` | Unchanged, inert |

Outputs give paths relative to the bundle root; they do not mean uncached
content exists. IDs, provenance, ordering, and report schema version `1` are
unchanged even though action and output meanings have changed. Update consumers
accordingly. `--check` detects changed expected bytes; pass `--overwrite` to
regenerate. PocKit does not edit installed bundles or remove obsolete files.

## Terminal output

| Mode | Output |
| --- | --- |
| Default terminal | Inline ViewKit progress and summaries; interactive report panels for `sources validate`, `sources plan`, `fetch`, and `skills generate` |
| Fetch / generation | Progress by finished sources / written artifacts (preflight for dry runs), not byte counts |
| 100% | Processing finished; individual sources may have failed, so inspect warnings and the exit code |
| `--json` | Complete plans, outcomes, paths, counts; stdout free of progress and panels; diagnostics remain plain text on stderr |
| `--plain`, `TERM=dumb`, redirected stdout | Plain text without panels or cursor controls; progress appears only as a final bar |
| Redirected stdin | No interactive report viewer or live redraw; terminal stdout still shows final progress and summary panels |
| `NO_COLOR` | Terminal panels without color; interactive reports still work |
| Small terminals | The interactive viewer uses the terminal width and needs at least 28 columns × 14 rows. Static panels are capped at 100 columns; below 12 columns, use text output |
| Terminal safety | Strip control sequences from report data; use the normal screen and restore terminal input mode on close |

Reports and summaries use slate-blue cards with pale-blue headings. Progress
uses teal while working, green when complete, and olive when incomplete. The
status is always written out, even when colors are disabled.

The focused panel uses 12–21 rows, depending on terminal height, plus a
two-row footer. Only the focused panel is shown by default. Pass
`--show-inactive-panels` to include 12-row previews of other panels when
there's room. Resizing rewraps the text and keeps each panel's scroll offset
where it still fits. If the terminal becomes too small, the viewer asks you
to resize it.

Use **Tab** or **Shift+Tab** to switch panels; **↑/↓**, **j/k**, or
**Page Up/Page Down** to scroll; and **Home/End** to jump to the first or last
page. Press **q**, **Esc**, or **Ctrl+C** to close the viewer without changing the
report's exit status. The summary stays in the terminal's scrollback. Use
`--plain` to skip the viewer.

Progress panels redraw only their own lines. They stay in the terminal's normal
scrollback when the command finishes. Progress panels distinguish complete and
incomplete runs; 100% measures processing, not source availability. Help and
`config schema` output remain plain text and raw JSON, respectively.

Run `pockit` for help, or append `--help` to a subcommand for its flags. Use
`--` for long flags (for example, `--json`). For Pi reset, use `plan --out`
to write a plan and `apply --plan` to read it.

Fetch commands authorize collection; generation commands
write offline output. Pass `--overwrite` to allow replacement or `--dry-run` to
preview. The report viewer does not ask for confirmation or change files. You can cancel an
operation, but completed writes may remain under the partial-write rules.

## Architecture and verification

```text
main.go → cmd → internal/app session → catalog / inheritance / planning
                                     → fetching / cache / skills
              → internal/ui (terminal rendering)
```

The module root is the only executable package, so `go install` names the binary
`pockit`. The Cobra commands, flags, CLI handlers, and tests live in `cmd/`;
domain logic stays under `internal/`. ViewKit detects terminal capabilities,
prints static panels, redraws progress, and renders report scroll windows.
PocKit supplies report content, progress counts, and output policy. Its small
Bubble Tea adapter only hosts report navigation inline; ViewKit's inline host
supports text prompts, not a multi-panel report pager.
Catalog workflows pass their resolved plans directly to fetching or generation.
Tests use temporary directories, fixture catalogs, and local HTTP servers through
a test-only transport. There is no production flag to disable network policy.

```sh
test -z "$(gofmt -l main.go cmd data internal integration)"
go vet ./...
go test ./...
go test -race ./...
go build .
```

For reproducible builds, use `-trimpath -buildvcs=false -ldflags=-buildid=` with
the same Go toolchain, target, CGO settings, and dependencies. The release
procedure compares two builds and validates embedded defaults outside the
checkout. See the [verification notes](verification.md) for safety coverage and
recorded baseline failures. These checks need no live credentials or services.
