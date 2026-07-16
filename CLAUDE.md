# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository overview

This is a multi-language learning/experimentation workspace. Each `code/<lang>-lab/` directory is a self-contained toy project with no dependencies between labs.

## Language labs

### Go (`code/go-lab/`)
- Go 1.26.4 module (`go-lab`)
- Run: `go run main.go`

### Python (`code/python-lab/`)
- Python >=3.14, managed with `uv`
- Virtualenv at `.venv/` (auto-created by `uv`)
- Dependencies: `requests`, `beautifulsoup4`, `lxml`
- Run: `uv run main.py` or `uv run python main.py`
- Add deps: `uv add <package>`, sync: `uv sync`

### Rust (`code/rust-lab/`)
- Edition 2024, no external dependencies
- Run: `cargo run`
- Build: `cargo build`
- VS Code uses `rust-analyzer` linked to `code/rust-lab/Cargo.toml`

## VS Code

Workspace settings (`.vscode/settings.json`) configure the Rust analyzer and Python interpreter paths relative to `${workspaceFolder}`.

## LSP (Language Server Protocol)

This project has LSP fully configured for Claude Code. **Prefer LSP over grep for code navigation and symbol lookups.**

Available operations:
- `goToDefinition`, `findReferences`, `hover`, `documentSymbol`, `workspaceSymbol`
- `goToImplementation`, `prepareCallHierarchy`, `incomingCalls`, `outgoingCalls`

Installed language servers:
- **Go (`.go`)**: gopls — `/Users/outsider/go/bin/gopls`
- **Python (`.py`)**: pyright — `/opt/homebrew/bin/pyright`
- **Rust (`.rs`)**: rust-analyzer — via rustup

When you need to find where a function is defined, look up symbol references, or navigate code, **call the LSP tool first** before falling back to grep/ripgrep.

## Notes

The `notes/` directory holds reference material organized by topic (`interview/`, `lang/`, `system-desgin/`).
