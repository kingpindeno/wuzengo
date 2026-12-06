# Task 9 Brief: Web Dashboard (`web/dashboard/`)

**Plan:** docs/superpowers/plans/2026-12-05-wuzengo-c2server-rewrite.md
**Task:** 9 of 12
**Project:** WUZENGO C2 Server Rewrite
**Working Tree:** /home/kingpin/Documents/WUZEN0/wuzen_KE/wuzengo_source

---

## Requirements (verbatim from plan)

### Files to Create
- `web/dashboard/index.tmpl` (converted from `recovered/upstream/index.ejs`)
- `web/dashboard/assets/vnc.js` (WebSocket VNC client)
- `internal/c2/dashboard.go` (handler)

### Implementation Steps (from plan)

1. **Step 1:** Convert `index.ejs` to `index.tmpl`
2. **Step 2:** Implement VNC WebSocket client in `vnc.js`
3. **Step 3:** Implement dashboard handler
4. **Step 4:** Test rendering
5. **Step 5:** Commit

### Implementation Details

**Template Conversion:**
```go
// Replace <%= device %> with {{.Device}}
// Replace <%= status ? 'online' : 'offline' %> with {{if .Status}}online{{else}}offline{{end}}
// Embed CSS/JS inline or as separate embedded assets
```

**VNC WebSocket Client (`vnc.js`):**
```javascript
// Connect to /api/v1/agent/vnc?id={{.DeviceID}}
// Receive binary frames, render to <canvas>
// Handle resize, quality scaling
```

**Dashboard Handler:**
```go
func HandleDashboardIndex(c *gin.Context, reg Registry) {
	devices, _ := reg.ListDevices(c.Request.Context())
	// Render template with devices
}
```

### Global Constraints (from plan)
- Go version: 1.23+
- Single binary output: `CGO_ENABLED=0` for static Linux binary
- All comments and code in English only
- Use `html/template` + `//go:embed` for dashboard
- Convert recovered/upstream/index.ejs to Go template

---

## Test Requirements

- `curl http://localhost:3000/` renders dashboard with device list
- VNC WebSocket connects and renders frames to canvas
- Device detail view shows battery, OS, country, IP, timeline

---

## Report Contract

Write full report to: `.superpowers/sdd/wuzengo-c2server/task-9-report.md`