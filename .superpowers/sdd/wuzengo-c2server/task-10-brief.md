# Task 10 Brief: Integration Tests & E2E Verification

**Plan:** docs/superpowers/plans/2026-12-05-wuzengo-c2server-rewrite.md
**Task:** 10 of 12
**Project:** WUZENGO C2 Server Rewrite
**Working Tree:** /home/kingpin/Documents/WUZEN0/wuzen_KE/wuzengo_source

---

## Requirements (verbatim from plan)

### Files to Create
- `integration_test.go` (build tag `integration`)
- `testutils/` helpers

### Implementation Steps (from plan)

1. **Step 1:** Write integration test with testcontainers
2. **Step 2:** Run integration tests
3. **Step 3:** Manual E2E with real Kotlin agent (optional)
4. **Step 4:** Commit

### Implementation Details

```go
// +build integration

func TestE2E_LegacyAgentFlow(t *testing.T) {
	// Start BadgerDB container (or use local)
	// Start mock Telegram server (or use test bot token)
	// Build c2server binary
	// Start c2server process
	// Simulate legacy agent:
	//  1. POST /call type=ac -> register
	//  2. GET /call?id=... -> poll
	//  3. Send Telegram keyboard command
	//  4. Verify agent receives command
	//  5. POST /call type=t -> exfil
	//  6. Verify Telegram receives exfil
}
```

### Global Constraints (from plan)
- Go version: 1.23+
- Single binary output: `CGO_ENABLED=0` for static Linux binary
- All comments and code in English only
- Use testcontainers-go for BadgerDB, mock Telegram

---

## Test Requirements

- `go test -tags=integration ./...` passes
- Legacy agent flow: register -> poll -> command -> exfil works end-to-end

---

## Report Contract

Write full report to: `.superpowers/sdd/wuzengo-c2server/task-10-report.md`