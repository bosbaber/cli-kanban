---
name: cli-kanban
description: "CLI kanban board for task/issue management with SQLite persistence. Use when: creating tasks, tracking issues, managing work items, moving tasks between states (backlog/todo/inprogress/done), viewing task history, backing up task data, listing tasks by state or priority. Trigger on: 'create task', 'create issue', 'add to backlog', 'move to done', 'what tasks', 'list issues', 'show backlog', 'task status', 'kanban', 'backup tasks', 'dump tasks'."
argument-hint: "What to do: create/list/view/move/edit/delete issues, backup/restore, dump"
---

# cli-kanban

A CLI kanban board for managing issues. Uses human-readable slug references (e.g. `2026-03-24-fix-the-login-bug`) designed for LLM-friendly workflows.

## Setup

The binary must be built before first use:

```bash
cd <this-skill-directory>
make build
```

This produces `bin/kanban`. Either add it to `$PATH` or invoke it with the full path.

**Requirements:** Go 1.21+, GCC (for CGO/SQLite).

## Database Location

- Default: `~/.cli-kanban/kanban.db`
- Override: `export CLI_KANBAN_DB=/path/to/kanban.db`
- Directory is created automatically on first run.

## Command Reference

### Create an issue

```bash
kanban create "<summary>" [--description "<text>"] [--priority <level>] [--state <state>] [--due <YYYY-MM-DD>]
```

- Returns a reference slug like `2026-03-24-fix-the-login-bug`
- Defaults: state=`backlog`, priority=`medium`
- Duplicate slugs on same day get `-2`, `-3` suffix

### List issues

```bash
kanban list [--state <state>] [--priority <level>] [--json]
```

### View an issue

```bash
kanban view <reference> [--json]
```

- Supports partial matching: `fix-the-login-bug` finds `2026-03-24-fix-the-login-bug`

### Move an issue to a new state

```bash
kanban move <reference> <state>
```

### Edit an issue

```bash
kanban edit <reference> [--summary "<text>"] [--description "<text>"] [--priority <level>] [--due <YYYY-MM-DD>]
```

### Add a comment

```bash
kanban comment <reference> "<text>"
```

### View history

```bash
kanban history <reference> [--json]
```

### Delete an issue

```bash
kanban delete <reference>
```

### Settings

```bash
kanban settings [--json]
```

Shows database path, backup directory, and DB size.

### Backup

```bash
kanban backup [--json]
```

Copies database to `<db-dir>/backups/<YYYY-MM-DD_HHMMSS>.db`.

### Restore

```bash
kanban restore <backup-name>
```

Restores from a named backup (use `list-backups` to find names).

### List backups

```bash
kanban list-backups [--json]
```

### SQL Dump

```bash
kanban dump [--json]
```

Default output is SQL (schema + INSERT statements). With `--json`, outputs all issues as JSON.

## States

| State | Meaning |
|-------|---------|
| `backlog` | Default for new issues |
| `todo` | Planned for action |
| `inprogress` | Currently being worked on |
| `done` | Completed |

All transitions between states are allowed.

## Priorities

`low` · `medium` (default) · `high` · `critical`

## Reference Format

References are human-readable slugs: `YYYY-MM-DD-slugified-summary`

- Generated from summary: lowercased, non-alphanumeric stripped (hyphens preserved), spaces → hyphens
- Example: `"Fix bug #123 & re-test!"` on 2026-03-24 → `2026-03-24-fix-bug-123-re-test`
- Partial matching: provide just the slug portion (e.g. `fix-bug-123`) to match

## JSON Output

All read commands support `--json` for structured output, useful for piping into other tools or parsing programmatically.

## Typical Agent Workflow

```bash
# Start of day: check what's in progress
kanban list --state inprogress

# Create a task for new work
kanban create "Implement user auth" --priority high --description "Add JWT-based auth to API"

# Move through workflow
kanban move implement-user-auth todo
kanban move implement-user-auth inprogress

# Add notes as you go
kanban comment implement-user-auth "Added middleware, need to add token refresh"

# Review what's done
kanban list --state done

# Backup before risky operations
kanban backup
```

## Development

```bash
make test    # lint + unit tests (75% coverage gate) + BDD tests
make build   # build to bin/kanban
make lint    # golangci-lint only
```
