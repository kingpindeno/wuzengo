# Task 3 Brief: BadgerDB Registry (`internal/c2/registry.go`)

**Plan:** docs/superpowers/plans/2026-12-05-wuzengo-c2server-rewrite.md
**Task:** 3 of 12
**Project:** WUZENGO C2 Server Rewrite
**Working Tree:** /home/kingpin/Documents/WUZEN0/WUZEN

---

## Requirements (verbatim from plan)

### Files to Create
- `internal/c2/registry.go`
- `internal/c2/registry_test.go`

### Interfaces
- Consumes: `config.DatabaseConfig`, `pkg/models.Device`, `pkg/models.Command`
- Produces: `Registry` interface with CRUD + TTL + indexes

### Registry Interface (exact from plan)

```go
type Registry interface {
	// Devices
	CreateDevice(ctx context.Context, d *Device) error
	GetDevice(ctx context.Context, uuid string) (*Device, error)
	UpdateDevice(ctx context.Context, d *Device) error
	DeleteDevice(ctx context.Context, uuid string) error
	ListDevices(ctx context.Context) ([]*Device, error)
	GetDeviceByThreadID(ctx context.Context, threadID int) (*Device, error)

	// Commands
	CreateCommand(ctx context.Context, c *Command) error
	GetPendingCommand(ctx context.Context, deviceID string) (*Command, error)
	MarkCommandDelivered(ctx context.Context, commandID string) error
	CleanupExpiredCommands(ctx context.Context) error

	// Stats
	GetStats(ctx context.Context) (map[string]int, error)

	Close() error
}
```

### Key Implementation Details

**Key Schema:**
- Device keys: `"device:<uuid>"`
- ThreadID index: `"thread:<thread_id>"` -> uuid
- Command keys: `"cmd:<command_id>"`
- Device command queue: `"queue:<device_id>:<command_id>"` -> score (timestamp)

**TTL Cleanup:**
- Background goroutine runs every 5 minutes
- Removes expired commands (where `ExpiresAt < now`)

### Global Constraints (from plan)
- Go version: 1.23+
- Single binary output: `CGO_ENABLED=0` for static Linux binary
- BadgerDB v4 in `data/badger/` — no CGO, ACID, TTL support
- All comments and code in English only

---

## Test Requirements (exact from plan)

### Test: `TestRegistry_DeviceCRUD`
- Create device with UUID, ThreadID, etc.
- Get device by UUID
- Update device (change battery)
- List devices
- Delete device
- Get device by ThreadID
- Expected: PASS after implementation

### Test: `TestRegistry_CommandQueue`
- CreateCommand, GetPendingCommand, MarkCommandDelivered
- TTL cleanup
- Expected: PASS after implementation

---

## Implementation Steps (from plan)

1. **Step 1:** Write failing test for device CRUD (`internal/c2/registry_test.go`)
2. **Step 2:** Run test to verify it fails
3. **Step 3:** Implement `NewRegistry` and all methods in `internal/c2/registry.go`
4. **Step 4:** Run test to verify it passes
4. **Step 5:** Add command tests
5. **Step 6:** Commit

---

## Report Contract

Write full report to: `.superpowers/sdd/wuzengo-c2server/task-3-report.md`

Report must include:
- Status: DONE / DONE_WITH_CONCERNS / NEEDS_CONTEXT / BLOCKED
- Commits made (with SHAs)
- Test summary (which tests pass/fail)
- Any concerns or deviations from spec
- Files created/modified

Return only status, commits, one-line test summary, and concerns in your response.