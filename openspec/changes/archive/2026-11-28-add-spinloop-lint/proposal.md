## Why

The spinloop configs in this repository (and the wider `spinloop-ai` org, and
any consumer of the `remote-llms` configs) are only ever exercised by launching
inference engines, which downloads weights, holds a GPU and — for the cloud
environments — bills an AWS account. A typo in a `Spinloop` or a `preset.ini`
therefore surfaces as a broken deploy, not as a lint failure.

`spinloop-lint` is a small, offline Go CLI that parses a Spinloop file and the
preset it references, validates both against the dialects the real `spinloop`
CLI speaks, and exits non-zero with every problem it found. It is meant to run
on push, in this repo's GitHub Actions workflow, so a bad config is caught
before it reaches anyone's machine.

## What Changes

- A Go CLI (`spinloop-lint`) that takes Spinloop paths, directories containing
  one, or a directory to walk recursively, and lints each.
- A Spinloop parser/validator: keyword set, required `PROVIDER`, one-of-`MODEL`
  or `ALIAS`, per-keyword single-occurrence rules (`PARAM` and `ENV` repeatable),
  human-suffix sizes (`128k`, `1.5m`), integer `PARALLEL`, `ENV KEY=VALUE`,
  `PARAM` key/value grammar, `BASEURL` scheme, env-reference grammar
  (`$FOO`, `${FOO}`, `${FOO:-fallback}`, `$$`), the removed `REMOTE` keyword,
  and case-insensitive keywords.
- A preset parser/validator for the `PRESET` a Spinloop names: INI structure
  (`[*]`/`[global]` defaults, named sections, `key = value`, `#`/`;` comments),
  duplicate sections, section selection against the effective model name, and
  env-reference grammar on entry values.
- A GitHub Action (`spinloop-ai/spinloop-lint`) so any repository can lint its
  Spinloops on push — not only spinloop-ai repos.
- CI/CD: build, test and vet on push/PR; a release workflow building and
  publishing binaries and the Action; Apache-2.0 licence.

Non-goals:

- Not a general INI linter. Presets are validated for the Spinloop dialect
  (structure, sections, selection), not against a full per-engine flag catalogue.
- No network, no AWS, no inference engines, no harness config. Pure static lint.
- No fix-on-the-fly. The linter reports; it does not rewrite.

## Impact

- New repo: `spinloop-ai/spinloop-lint` (public, Apache-2.0).
- New workflow in `outofcoffee/remote-llms` consuming the Action.
- Affected specs: none (new project).
