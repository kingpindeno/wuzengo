# Task 11 Brief: Build & Release Pipeline

**Plan:** docs/superpowers/plans/2026-12-05-wuzengo-c2server-rewrite.md
**Task:** 11 of 12
**Project:** WUZENGO C2 Server Rewrite
**Working Tree:** /home/kingpin/Documents/WUZEN0/wuzen_KE/wuzengo_source

---

## Requirements (verbatim from plan)

### Files to Create
- `.goreleaser.yml`
- `.github/workflows/release.yml`
- Update: `Makefile` with `release` target

### Implementation Steps (from plan)

1. **Step 1:** Create `.goreleaser.yml`
2. **Step 2:** Create GitHub Actions workflow
3. **Step 3:** Test snapshot build
4. **Step 4:** Commit

### Implementation Details

```yaml
# .goreleaser.yml
project_name: wuzengo
before:
  hooks:
    - go mod tidy
builds:
  - id: c2server
    main: ./cmd/c2server
    binary: wuzengo-c2server
    ldflags: -s -w -X main.version={{.Version}} -X main.commit={{.Commit}}
    goos: [linux, windows, darwin]
    goarch: [amd64, arm64]
  - id: config-wizard
    main: ./cmd/config-wizard
    binary: wuzengo-config-wizard
    goos: [linux, windows, darwin]
    goarch: [amd64, arm64]
  - id: phishgen
    main: ./cmd/phishgen
    binary: wuzengo-phishgen
    goos: [linux, windows, darwin]
    goarch: [amd64, arm64]
archives:
  - format: tar.gz
    name_template: "{{.ProjectName}}-{{.Version}}-{{.Os}}-{{.Arch}}"
checksum:
  name_template: "{{.ProjectName}}-{{.Version}}-checksums.txt"
snapshot:
  version_schema: "{{.Version}}-next"
release:
  github:
    owner: your-org
    name: wuzengo
  draft: true
```

```yaml
# .github/workflows/release.yml
on:
  push:
    tags: ['v*']
jobs:
  goreleaser:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.23' }
      - uses: goreleaser/goreleaser-action@v5
        with: { version: latest, args: release --clean }
        env: { GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }} }
```

### Global Constraints (from plan)
- Go version: 1.23+
- Single binary output: `CGO_ENABLED=0` for static Linux binary
- Multi-platform: Linux/Windows/macOS × amd64/arm64

---

## Test Requirements

- `goreleaser build --snapshot --clean` produces 18 artifacts (3 binaries × 6 platforms)
- All binaries run correctly on their respective platforms

---

## Report Contract

Write full report to: `.superpowers/sdd/wuzengo-c2server/task-11-report.md`