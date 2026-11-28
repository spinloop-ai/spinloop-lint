# spinloop-lint Specification

## Purpose
TBD - created by archiving change add-spinloop-lint. Update Purpose after archive.

## Requirements

### Requirement: Linting a Spinloop file

The linter SHALL parse and validate every Spinloop file it is given, reporting
every problem it finds (not just the first), one finding per line, with a
line number where the problem has one. A file that cannot be read SHALL be
reported as a finding, not crash the run.

#### Scenario: Clean file

- **WHEN** the linter is given a well-formed Spinloop
- **THEN** it reports no findings for that file

#### Scenario: Multiple problems in one file

- **WHEN** a file has an unknown keyword, a bad size and a duplicate `PROVIDER`
- **THEN** the linter reports all three problems and exits non-zero

### Requirement: Dialect validation

The linter SHALL agree with the spinloop CLI's dialect, not a re-invention of
it. It SHALL fail: an unknown keyword (naming the expected set); a `REMOTE`
line (naming the replacement, `spinloop cloud deploy --node <name>`); a
`PROVIDER` that is missing or is not in the known provider catalogue; any
keyword repeated, except `PARAM` and `ENV`; a missing value or an
over-valued line; `OUTPUT` greater than `CONTEXT`; a `PARALLEL` that is not a
positive integer; a `BASEURL` that is not an absolute URL with a scheme; a
missing `MODEL`, `ALIAS`, or a `PARAM` naming the model for an engine that
takes its model as a flag (`llamacpp`, `mtplx`, `unsloth`); and an environment
reference that the CLI would reject (an unterminated `${`, an invalid or empty
name, or a form other than `${NAME}` / `${NAME:-default}`).

#### Scenario: REMOTE line

- **WHEN** a Spinloop contains `REMOTE something`
- **THEN** the linter reports the line and the replacement, and names the
  removed keyword

#### Scenario: Unknown provider

- **WHEN** a Spinloop names a provider the catalogue does not know
- **THEN** the linter reports the unknown provider and lists the known ones

#### Scenario: Model stands in via PARAM

- **WHEN** a `llamacpp` Spinloop states `PARAM hf = org/model:quant` and no
  `MODEL`
- **THEN** the linter does not report a missing model

#### Scenario: vLLM PARAM cannot stand in

- **WHEN** a `vllm` Spinloop states `PARAM hf = org/model:quant` and no
  `MODEL`
- **THEN** the linter reports a missing model

### Requirement: Size and value leniency

The linter SHALL parse `CONTEXT` and `OUTPUT` with the same lenient size
grammar the CLI uses (case-insensitive k/m/g/t suffixes, fractional values,
commas and underscores ignored, a trailing "tokens" word tolerated), and SHALL
accept `ENV KEY=VALUE` with a non-empty key (value may be empty) and any
`PARAM key = value` form.

#### Scenario: Lenient size

- **WHEN** a Spinloop states `CONTEXT 128,000`
- **THEN** the linter accepts it

#### Scenario: Empty ENV value

- **WHEN** a Spinloop states `ENV AWS_PROFILE=`
- **THEN** the linter accepts it

### Requirement: Path handling

The linter SHALL accept file paths and directory paths. A directory SHALL be
walked recursively for files named `Spinloop`, skipping hidden directories;
files passed explicitly SHALL be linted as Spinloops regardless of name. A
path that cannot be stat'ed SHALL be a fatal invocation error.

#### Scenario: Recursive walk

- **WHEN** the linter is given a directory
- **THEN** it lints every file named `Spinloop` under it, and no other files

#### Scenario: Hidden directories skipped

- **WHEN** a directory contains a hidden directory with a `Spinloop`
- **THEN** the linter does not lint it

### Requirement: Exit codes

The linter SHALL exit 0 when the configs are clean, 1 when findings exist, and
2 on invocation or IO errors (a missing path, no Spinloop found, or bad
arguments).

#### Scenario: Clean run

- **WHEN** every linted Spinloop is clean
- **THEN** the linter exits 0

#### Scenario: Findings

- **WHEN** any finding exists
- **THEN** the linter exits 1 and prints the findings

#### Scenario: Missing path

- **WHEN** a path does not exist
- **THEN** the linter exits 2
