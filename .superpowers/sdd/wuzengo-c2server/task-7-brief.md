# Task 7 Brief: Config Wizard CLI (`cmd/config-wizard/main.go`)

**Plan:** docs/superpowers/plans/2026-12-05-wuzengo-c2server-rewrite.md
**Task:** 7 of 12
**Project:** WUZENGO C2 Server Rewrite
**Working Tree:** /home/kingpin/Documents/WUZEN0/wuzen_KE/wuzengo_source

---

## Requirements (verbatim from plan)

### Files to Create
- `cmd/config-wizard/main.go`

### Interfaces
- Consumes: `config.Config` struct, `age` encryption
- Produces: Interactive CLI that generates `config.yaml` + `secrets.yaml.age`

### Implementation Steps (from plan)

1. **Step 1:** Implement `cmd/config-wizard/main.go` using Cobra + Bubble Tea
2. **Step 2:** Build and test
3. **Step 3:** Commit

### Implementation Details

```go
package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "config-wizard",
	Short: "Interactive WUZENGO configuration generator",
	Run: func(cmd *cobra.Command, args []string) {
		p := tea.NewProgram(initialModel())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// Bubble Tea model with steps:
// 1. Server config (host, port, metrics port)
// 2. Telegram config (4 bot tokens + chat IDs)
// 3. Database path
// 4. Phishing config
// 5. TLS config
// 6. Generate Age key if needed, encrypt secrets
// 7. Write config.yaml + secrets.yaml.age
```

### Global Constraints (from plan)
- Go version: 1.23+
- Single binary output: `CGO_ENABLED=0` for static Linux binary
- All comments and code in English only
- Use Cobra for CLI, Bubble Tea for TUI
- Generate Age key pair, encrypt secrets with Age

---

## Test Requirements

- Binary builds: `go build -o bin/config-wizard ./cmd/config-wizard`
- Runs interactively and generates valid `config.yaml` + `secrets.yaml.age`
- Generated config passes `config.LoadConfig` validation

---

## Report Contract

Write full report to: `.superpowers/sdd/wuzengo-c2server/task-7-report.md`

Report must include:
- Status: DONE / DONE_WITH_CONCERNS / NEEDS_CONTEXT / BLOCKED
- Commits made (with SHAs)
- Test summary (which tests pass/fail)
- Any concerns or deviations from spec
- Files created/modified