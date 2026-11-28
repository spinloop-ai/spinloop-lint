# preset-lint Specification

## Purpose
TBD - created by archiving change add-spinloop-lint. Update Purpose after archive.

## Requirements

### Requirement: Preset validation

When a Spinloop references a preset file, the linter SHALL parse and validate
that preset: INI structure (`[*]`/`[global]` shared-defaults sections, named
sections, `key = value` or `key: value` entries, `#`/`;` comments), a finding
for every malformed line, duplicate sections, and environment-reference
grammar on entry values.

#### Scenario: Malformed section header

- **WHEN** a preset contains `[not closed`
- **THEN** the linter reports the line as a malformed section header

#### Scenario: Duplicate section

- **WHEN** a preset defines the same section name twice
- **THEN** the linter reports the duplicate, naming the first occurrence

### Requirement: Section selection

The linter SHALL apply the same section-selection rule the CLI's `serve` and
`cloud deploy` apply: the preset's sections are named by the Spinloop's
`ALIAS`, so with more than one section the linter SHALL require one of the
sections to match the ALIAS (case-insensitively). A single-section preset
SHALL always be acceptable (label-only serving). A Spinloop with no `ALIAS`
and no `MODEL`-selected section SHALL fail a multi-section preset, naming the
available sections.

#### Scenario: Section match

- **WHEN** the Spinloop's ALIAS matches a preset section
- **THEN** the linter accepts the preset

#### Scenario: No section match

- **WHEN** no preset section matches the ALIAS and the preset has more than
  one section
- **THEN** the linter reports the missing section and lists the available
  ones

#### Scenario: Single-section preset

- **WHEN** the preset has exactly one section and the ALIAS does not match it
- **THEN** the linter accepts the preset (label-only serving)

### Requirement: Preset path resolution

The linter SHALL resolve a relative `PRESET` against the Spinloop's own
directory, exactly as the CLI does. A `PRESET` that is a URL SHALL be skipped
(offline); a `PRESET` whose path carries an environment reference that cannot
be resolved SHALL be skipped with a finding naming the Spinloop. A preset
that cannot be read SHALL be a finding on the Spinloop's `PRESET` line.

#### Scenario: Missing preset

- **WHEN** the Spinloop names a `PRESET` that does not exist
- **THEN** the linter reports the unreadable preset on the Spinloop's `PRESET`
  line

#### Scenario: URL preset

- **WHEN** the Spinloop names a URL as its `PRESET`
- **THEN** the linter does not fetch or parse it
