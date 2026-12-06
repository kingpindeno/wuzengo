# SDD ledger — plan: /home/kingpin/Documents/WUZEN0/WUZEN/docs/superpowers/plans/2026-12-05-wuzengo-c2server-rewrite.md

Project: WUZENGO C2 Server Rewrite (Phase 1-5)
Started: 2026-12-05
Plan: docs/superpowers/plans/2026-12-05-wuzengo-c2server-rewrite.md

---

## Checklist — All Tasks (Phase 0-5)

### Phase 0: Foundation (Complete ✅)
- [x] Task 0: Project Scaffold & Tooling
  - [x] Go module init
  - [x] Directory structure
  - [x] go.mod with dependencies
  - [x] Makefile
  - [x] .golangci.yml
  - [x] Dockerfile
  - [x] docker-compose.yml
  - [x] configs/config.yaml.example
  - [x] configs/secrets.yaml.example
  - [x] go mod tidy

### Phase 1: Core C2 Server (In Progress)

#### Task 1: Configuration System (`internal/config/`) ✅ COMPLETE
- [x] 1.1: Write failing test for config loading
- [x] 1.2: Run test to verify it fails
- [x] 1.3: Implement `LoadConfig` in `internal/config/config.go`
- [x] 1.4: Implement `DecryptSecrets` in `internal/config/secrets.go`
- [x] 1.5: Run test to verify it passes
- [x] 1.6: Add validation test
- [x] 1.7: Commit (4724146)

#### Task 2: Data Models (`pkg/models/`) ✅ COMPLETE
- [x] 2.1: Write failing test for JSON/MsgPack round-trip
- [x] 2.2: Run test to verify it fails
- [x] 2.3: Implement all model files (device.go, command.go, exfil.go, vnc.go, phish.go)
- [x] 2.4: Run test to verify it passes
- [x] 2.5: Commit (5fc3e37)

#### Task 3: BadgerDB Registry (`internal/c2/registry.go`) ✅ COMPLETE
- [x] 3.1: Write failing test for device CRUD
- [x] 3.2: Run test to verify it fails
- [x] 3.3: Implement `NewRegistry` and all methods
- [x] 3.4: Run test to verify it passes
- [x] 3.5: Add command tests
- [x] 3.6: Commit (44735c0)

#### Task 4: Telegram Bot Integration (`internal/c2/telegram.go`) ✅ COMPLETE
- [x] 4.1: Write failing test for keyboard mapping
- [x] 4.2: Run test to verify it fails
- [x] 4.3: Implement `internal/c2/telegram.go`
- [x] 4.4: Run test to verify it passes
- [x] 4.5: Commit (c22641b)

#### Task 5: HTTP/WebSocket Server (`internal/c2/server.go`, `routes.go`, `ws.go`, `handlers.go`)
- [ ] 5.1: Write failing test for legacy poll handler
- [ ] 5.2: Run test to verify it fails
- [ ] 5.3: Implement `internal/c2/routes.go` — all route registration
- [ ] 5.4: Implement `internal/c2/handlers.go` — all handler logic
- [ ] 5.5: Implement `internal/c2/ws.go` — WebSocket hub
- [ ] 5.6: Implement `internal/c2/server.go` — server lifecycle
- [ ] 5.7: Run tests to verify all handlers pass
- [ ] 5.8: Commit

#### Task 6: Main Entry Point (`cmd/c2server/main.go`)
- [ ] 6.1: Implement `cmd/c2server/main.go`
- [ ] 6.2: Build and verify binary runs
- [ ] 6.3: Commit

#### Task 7: Config Wizard CLI (`cmd/config-wizard/main.go`)
- [ ] 7.1: Implement `cmd/config-wizard/main.go` using Cobra + Bubble Tea
- [ ] 7.2: Build and test
- [ ] 7.3: Commit

#### Task 8: Phishing Kit (`internal/phishing/`)
- [ ] 8.1: Convert 5 priority phishing templates to Go templates
- [ ] 8.2: Implement `internal/phishing/renderer.go`
- [ ] 8.3: Implement `internal/phishing/exfil.go` handler
- [ ] 8.4: Register routes in `routes.go`
- [ ] 8.5: Implement `cmd/phishgen/main.go`
- [ ] 8.6: Test with 5 targets
- [ ] 8.7: Commit

#### Task 9: Web Dashboard (`web/dashboard/`)
- [ ] 9.1: Convert `index.ejs` to `index.tmpl`
- [ ] 9.2: Implement VNC WebSocket client in `vnc.js`
- [ ] 9.3: Implement dashboard handler
- [ ] 9.4: Test rendering
- [ ] 9.5: Commit

#### Task 10: Integration Tests & E2E Verification
- [ ] 10.1: Write integration test with testcontainers
- [ ] 10.2: Run integration tests
- [ ] 10.3: Manual E2E with real Kotlin agent (optional)
- [ ] 10.4: Commit

#### Task 11: Build & Release Pipeline
- [ ] 11.1: Create `.goreleaser.yml`
- [ ] 11.2: Create GitHub Actions workflow
- [ ] 11.3: Test snapshot build
- [ ] 11.4: Commit

#### Task 12: Documentation & Final Polish
- [ ] 12.1: Write `README.md`
- [ ] 12.2: Write migration guide
- [ ] 12.3: Final lint, test, build
- [ ] 12.4: Commit all docs

---

## Phase Boundaries

**Phase 1 (Core C2):** Tasks 1-7 — Configuration, Models, Registry, Telegram, HTTP/WS, Main, Config Wizard
**Phase 2 (Phishing + Dashboard):** Tasks 8-9 — Phishing Kit, Web Dashboard
**Phase 3 (Testing + Release):** Tasks 10-11 — Integration Tests, Build/Release
**Phase 4 (Docs):** Task 12 — Documentation
**Phase 5 (Go Agent Prototype - Optional):** Separate track

---

## Progress Tracking

| Task | Status | Commit Range | Notes |
|------|--------|--------------|-------|
| 0 | ✅ Complete | N/A | Scaffold done |
| 1 | ✅ Complete | 4724146 | Config System |
| 2 | ✅ Complete | 5fc3e37 | Data Models |
| 3 | ✅ Complete | 44735c0 | BadgerDB Registry |
| 4 | ✅ Complete | c22641b | Telegram Bot |
| 5 | ⏳ Pending | - | HTTP/WS Server |
| 6 | ⏳ Pending | - | Main Entry |
| 7 | ⏳ Pending | - | Config Wizard |
| 8 | ⏳ Pending | - | Phishing Kit |
| 9 | ⏳ Pending | - | Web Dashboard |
| 10 | ⏳ Pending | - | Integration Tests |
| 11 | ⏳ Pending | - | Build/Release |
| 12 | ⏳ Pending | - | Documentation |

---

## Rulings Log

| Ruling | Decision | Reason | Cost if Wrong |
|--------|----------|--------|---------------|
| Koanf version | v2.3.8 | v2.4.1 has missing provider dependency | Low - can upgrade later |
| Database default | Removed default for database.path | Validation must catch missing required field | Medium - config must provide path |
| Secrets merge | Direct load into main koanf | Merge from separate instance didn't work | Low - simpler approach |
| Registry implementation | Direct interface implementation | Simpler than separate struct + interface | Low |
| Telegram forum topics | Removed (lib doesn't support) | Library doesn't support MessageThreadID/CreateForumTopic | Medium - loses per-device forum topics |

---

## Review Findings (per task)

| Task | Spec ✅ | Quality ✅ | Parked Findings | Review Commit |
|------|---------|------------|-----------------|---------------|
| 0 | N/A | N/A | - | N/A |
| 1 | ✅ | ✅ | - | 4724146 |
| 2 | ✅ | ✅ | - | 5fc3e37 |
| 3 | ✅ | ✅ | - | 44735c0 |
| 4 | ✅ | ✅ | - | c22641b |