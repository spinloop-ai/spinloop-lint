# spinloop-lint

[![ci](https://github.com/spinloop-ai/spinloop-lint/actions/workflows/ci.yml/badge.svg)](https://github.com/spinloop-ai/spinloop-lint/actions/workflows/ci.yml)

A small, offline Go linter for [Spinloop](https://docs.spinloop.ai) configs —
the `Spinloop` files and the engine preset files they reference — that agrees
with the `spinloop` CLI's dialect rather than re-inventing it.

It parses a Spinloop, validates it against the real dialect (keyword set,
required `PROVIDER`, `MODEL`/`ALIAS`/model-`PARAM`, size and integer
grammar, env references, the removed `REMOTE` keyword), and — when the
Spinloop names a `PRESET` — validates the preset too (INI structure,
duplicate sections, section selection against the `ALIAS`, env references in
entry values). It reports **every** problem it finds, one finding per line,
and exits non-zero when it finds any.

## Install

Grab a binary from the [releases page](https://github.com/spinloop-ai/spinloop-lint/releases),
or build it:

```sh
go build -o spinloop-lint ./cmd/spinloop-lint
```

## Usage

```sh
spinloop-lint <path>...
```

Each path is a `Spinloop` file or a directory. A directory is walked
recursively for files named `Spinloop` (hidden directories are skipped).
A Spinloop lints its referenced preset too — relative `PRESET`s resolve
against the Spinloop's own directory, exactly as the CLI does.

```sh
$ spinloop-lint .
./dev-1/Spinloop:2: duplicate PROVIDER (already set on line 1)
./dev-1/Spinloop:12: PARAM jinja: unterminated environment reference ...

3 problem(s) in 1 file(s)
```

Exit codes:

| Code | Meaning |
|------|---------|
| 0    | clean |
| 1    | problems found |
| 2    | invocation or IO error (missing path, no Spinloop found, bad arguments) |

## Use it in a repo

As a composite GitHub Action (any repository, not just spinloop-ai):

```yaml
name: lint Spinloops
on: [push]
permissions:
  contents: read
jobs:
  spinloop-lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: spinloop-ai/spinloop-lint@v0.1.0
        with:
          version: v0.1.0
          path: .
```

## What it checks

**Spinloop files** — keyword set, `PROVIDER` required and once-only,
every other keyword at most once (`PARAM` and `ENV` repeat), at least one of
`MODEL`/`ALIAS`/a model-`PARAM`, lenient size grammar for `CONTEXT`/`OUTPUT`
(`128k`, `1.5m`, `128,000`, …), `OUTPUT` ≤ `CONTEXT`, `PARALLEL` a positive
integer, `BASEURL` an absolute URL, `ENV KEY=VALUE` with a non-empty name,
`PARAM` key/value grammar, environment references (`$FOO`, `${FOO}`,
`${FOO:-default}`, `$$`), the removed `REMOTE` keyword (reported with its
replacement), and unknown providers.

**Referenced presets** — INI structure (`[*]`/`[global]` shared defaults,
named sections, `key = value` / `key: value`, `#`/`;` comments), malformed
lines, duplicate sections, section selection against the `ALIAS` (a
single-section preset is always fine), and env references in entry values.
A preset that is a URL is skipped offline; an unreadable preset is a finding.

## Keeping in step with spinloop

This repo re-implements the Spinloop dialect by hand — the keyword set, the
provider catalogue, the base-URL aliases, the model-PARAM flag tables —
because the canonical dialect lives in `internal/` packages of the spinloop
module, which cannot be imported. A drift between this repo's copies and the
canonical source would fail silently, so a `sync` check compares them
against each other and fails loudly when they disagree.

Run it:

```sh
go test -tags sync ./internal/spinloop/
```

It fetches the canonical files from `spinloop-ai/spinloop` (default ref:
`main`; override with `SPINLOOP_REPO_REF`) and compares the dialect tables:
providers, keywords, base-URL aliases, and the model-PARAM flag tables. The
sync workflow runs it on push, weekly, and on demand; a failing check means
the canonical dialect moved and this repo must be updated to match.

The algorithms (size grammar, env-reference grammar, preset selection) are
ports, not tables, so a change to them in the canonical source will not fail
this check — review the canonical diff when it moves.

## Not checked

The full per-engine flag catalogue (the CLI validates that at launch), model
references against a live catalogue (offline by design), and harness
configuration (not this tool's job).

## License

[Apache-2.0](LICENSE)
