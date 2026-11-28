## 1. Scaffolding

- [ ] 1.1 Go module `github.com/spinloop-ai/spinloop-lint`; cmd/spinloop-lint; internal packages
- [ ] 1.2 CI: build, test, vet, gofmt check on push/PR; release workflow (goreleaser) for tags

## 2. Spinloop parsing and validation

- [ ] 2.1 Parser: keyword lines, comments, case-insensitive keywords, env-ref grammar
- [ ] 2.2 Validators: required/single-occurrence rules, size grammar, PARALLEL, ENV, PARAM, BASEURL, REMOTE
- [ ] 2.3 Tests

## 3. Preset parsing and validation

- [ ] 3.1 Parser: [*]/[global], named sections, key = value/: , #/; comments, env refs
- [ ] 3.2 Validators: duplicate sections, section selection vs effective model, path resolution
- [ ] 3.3 Tests

## 4. CLI

- [ ] 4.1 Path handling: file, directory-with-Spinloop, recursive walk
- [ ] 4.2 Exit codes and output format (grouped by file, one finding per line)
- [ ] 4.3 Tests

## 5. Action and CI/CD

- [ ] 5.1 action.yml (composite) consuming the built binary, public and tag-pinned
- [ ] 5.2 README (what it does, how to consume, exit codes)
- [ ] 5.3 LICENSE (Apache-2.0), README badges, release workflow

## 6. Consumption in remote-llms

- [ ] 6.1 .github/workflows/lint.yml in remote-llms using the Action on push
- [ ] 6.2 Green on this repo's configs

## 7. Verify and archive

- [ ] 7.1 `go build ./...`, `go test ./... -race -cover` green (>= 80%)
- [ ] 7.2 `spinloop-lint` run against remote-llms configs: clean (or findings match expectations)
- [ ] 7.3 OpenSpec change validated and archived
