# Design: spinloop-lint

## Package layout

```
cmd/spinloop-lint/main.go   CLI: args, exit codes, output formatting
internal/spinloop/          Spinloop file: parse + validate (dialect rules)
internal/preset/            INI preset: parse + validate (structure, sections, selection)
internal/lint/              Finding type, aggregation, rendering
```

Stdlib only. The linter must agree with the real CLI, so the rules are
written from the documented dialect (docs.spinloop.ai, docs/spinloop-file.md,
docs/preset.md) rather than reverse-engineered from the binary.

## Validation model

- Parse-then-validate, always report all findings. A parse failure is a
  finding; a validation failure is a finding; nothing aborts the run.
- Exit codes: 0 clean, 1 lint errors found, 2 invocation/IO error (e.g. the
  named path does not exist). `--strict` is reserved for future use; not
  implemented.
- Path handling: a file is linted directly; a directory is linted for a
  Spinloop at its root; a recursive walk lints every Spinloop found
  (including presets referenced by those Spinloops).

## Rules

Spinloop:
- Keyword set: PROVIDER, MODEL, ALIAS, CONTEXT, OUTPUT, PARALLEL, BASEURL,
  PRESET, PARAM, ENV. Unknown keyword → error. `REMOTE` → error naming the
  replacement (`spinloop cloud deploy --node <name>`).
- `PROVIDER` required, exactly once; every other keyword at most once except
  `PARAM` and `ENV` (repeatable). Keywords case-insensitive; UPPERCASE is
  canonical.
- At least one of MODEL or ALIAS. `MODEL`/`ALIAS` non-empty.
- CONTEXT/OUTPUT parse via the lenient size grammar (k/m/g/t suffixes,
  commas, fractional, optional "tokens" word); OUTPUT ≤ CONTEXT when both
  parse.
- PARALLEL: plain integer ≥ 1.
- ENV: a single `KEY=VALUE` token (no spaces); KEY is a name. Repeatable.
- PARAM: key is a single token (no spaces); bare key or `key = value`; value
  may hold spaces and `=`. Repeatable. A PARAM key that names the model for the
  engine (`hf`/`model`/`hf-file` for llama.cpp, `model` for mtplx,
  `model`/`hf`/`hf-repo` for unsloth) is legal — it stands in for MODEL.
- BASEURL: absolute URL with a scheme.
- Env references: grammar-checked everywhere a value appears (`$FOO`,
  `${FOO}`, `${FOO:-default}`, `$$`; anything else with a `$` fails).
- Comments start with `#` (own line or trailing); blank lines ignored.

Preset (when PRESET is referenced):
- Structure: `[*]`/`[global]` are the only default sections; `[name]` sections
  are models; `key = value` or `key: value`; `#`/`;` comments; malformed
  headers and entries are findings with line numbers.
- No duplicate section names.
- If the Spinloop names an effective model (ALIAS, else MODEL) and the preset
  holds more than one section, one of them must match (case-insensitive);
  a single-section preset is always fine (label-only serving).
- Env-reference grammar on entry values.
- The PRESET path resolves against the Spinloop's directory; an unreadable
  file is a finding (unless it is a URL, which cannot be checked offline).

## What is deliberately not checked

- The full per-engine flag catalogue. The preset dialect is structural;
  flag spellings are spinloop's concern (and the CLI validates them at launch).
- Model references against a live catalogue — offline by design.
- Harness config — not this tool's job.
