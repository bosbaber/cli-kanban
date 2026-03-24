# cli-kanban

A CLI kanban board for managing issues, built with Go and SQLite. Designed as an agent skill — point your agent at this repo and it knows how to manage tasks.

## Agent Skill

This repo is a ready-to-use skill. The agent entry point is [SKILL.md](SKILL.md) which contains the full command reference, conventions, and workflow examples.

**Install as a skill:**
```bash
# Clone into your agent's skills directory
git clone <this-repo> ~/.openclaw/skills/cli-kanban

# Or symlink it
ln -s /path/to/cli-kanban ~/.openclaw/skills/cli-kanban
```

## Quick Start

```bash
make build          # builds bin/kanban
./bin/kanban create "Fix the login bug" --priority high
./bin/kanban list
```

## Install

```bash
go install github.com/bosbaber/cli-kanban@latest
```

Or build from source:

```bash
make build
```

## Usage

```bash
# Create an issue
kanban create "Fix the login bug" --description "Users cannot log in with SSO" --priority high

# List all issues
kanban list
kanban list --state todo --priority high
kanban list --json

# View an issue (full or partial reference)
kanban view 2026-03-24-fix-the-login-bug
kanban view fix-the-login-bug

# Move an issue
kanban move fix-the-login-bug inprogress

# Add a comment
kanban comment fix-the-login-bug "Found the root cause"

# View history
kanban history fix-the-login-bug

# Edit an issue
kanban edit fix-the-login-bug --priority critical --due 2026-04-01

# Delete an issue
kanban delete fix-the-login-bug

# View settings
kanban settings

# Backup / restore
kanban backup
kanban list-backups
kanban restore 2026-03-24_153000.db

# SQL dump (or JSON with --json)
kanban dump
```

## Configuration

Database location defaults to `~/.cli-kanban/kanban.db`. Override with:

```bash
export CLI_KANBAN_DB=/path/to/kanban.db
```

## Development

```bash
# Run all tests (lint + unit + BDD)
make test

# Just unit tests
make unit-test

# Just BDD tests
make e2e-test

# Build
make build
```

## States

- `backlog` (default)
- `todo`
- `inprogress`
- `done`

## Priorities

- `low`
- `medium` (default)
- `high`
- `critical`
