# Task 3 Report: BadgerDB Registry Implementation

**Status:** DONE

**Commit:** 44735c0

**Files Created/Modified:**
- `internal/c2/registry.go` (new)
- `internal/c2/registry_test.go` (new)
- `go.mod` (added github.com/dgraph-io/badger/v4)
- `go.sum` (updated)

**Test Summary:**
- `TestRegistry_DeviceCRUD` — PASS
- `TestRegistry_CommandQueue` — PASS
- All existing tests in `./...` — PASS
- Build with `CGO_ENABLED=0` — SUCCESS

**Implementation Details:**

### Registry Interface Implemented
- `CreateDevice`, `GetDevice`, `UpdateDevice`, `DeleteDevice`, `ListDevices`, `GetDeviceByThreadID`
- `CreateCommand`, `GetPendingCommand`, `MarkCommandDelivered`, `CleanupExpiredCommands`
- `GetStats`
- `Close`

### Key Schema (per spec)
- Device keys: `device:<uuid>`
- ThreadID index: `thread:<thread_id>` → uuid
- Command keys: `cmd:<command_id>`
- Device command queue: `queue:<device_id>:<command_id>` → score (timestamp)

### TTL Cleanup
- Background goroutine runs every 5 minutes
- Removes expired commands (where `ExpiresAt < now`) and delivered commands
- Cleans up both command and queue entries

### Serialization
- MsgPack (github.com/vmihailenco/msgpack/v5) for all data

### Concurrency
- Thread-safe BadgerDB transactions
- Proper cleanup on Close() with waitgroup

**Concerns:** None. All requirements from the brief satisfied.