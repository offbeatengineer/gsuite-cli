# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build Commands

```bash
make          # Build binary to ./gsuite (symlinked from /usr/local/bin/gsuite)
make test     # Run all tests
make lint     # Run golangci-lint
```

After code changes, run `make` to rebuild. The system binary is symlinked to `./gsuite`, so no install step needed.

## Architecture

GSuite CLI wraps Google Workspace APIs (Gmail, Drive, Docs, Sheets, Slides, Calendar) with a consistent interface.

**Layer structure:**
- `cmd/gsuite/` - Entry point
- `internal/commands/` - CLI commands (one file per service + root.go)
- `internal/services/` - Google API client wrappers (one package per service)
- `internal/output/` - JSON formatter, reference system, response caching
- `internal/auth/` - OAuth2 with keychain token storage, multi-profile support
- `internal/config/` - Config loading (viper)

**Key patterns:**

1. **Reference System**: List commands store short refs (m1, m2 for messages; f1, f2 for files; d1, d2 for docs; s1, s2 for sheets; p1, p2 for presentations; e1, e2 for events) in `.gsuite-cli/refs-<profile>.json` (current working directory). Refs reset on each list/search command.

2. **Output Format**: All commands return JSON: `{success, data, refs, meta}` or `{success, error}`. The `formatter` variable in commands handles this.

3. **Caching**: Large content cached to `.gsuite-cli/cache/<profile>/` (current working directory). Filenames are sanitized (special chars → `-`).

4. **Adding a new command**: Create command file in `internal/commands/`, create service client in `internal/services/<name>/`, register in root command's init().

## AI Agent Reference

See `SKILL.md` for command syntax and critical gotchas (e.g., Gmail `--label INBOX` requirement for inbox filtering).
