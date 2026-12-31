# worklog

> **Instant terminal logger (<15ms) for tasks and thoughts with native Obsidian compatibility.**

`worklog` is a native terminal CLI tool designed for zero-latency capture of tasks and ideas to prevent context-switch decay. It writes directly to plain Markdown files (`tasks.md` and `journal.md`) that live inside an Obsidian vault or standalone directory.

<p align="center">
  <img src="assets/worklog-tasks.png" alt="worklog tasks dashboard" width="100%">
</p>

---

## Features

- **⚡ Zero-Latency (<15ms):** Compiled Go binary using direct append-only disk writes (`O_APPEND`).
- **📝 Obsidian & Local-First:** Writes standard GitHub-flavored Markdown checkboxes and bullet entries. Fully compatible with Obsidian's file watcher, Dataview, and plain text editors.
- **🛡️ Atomic Mutations:** Safe temp-file rewrites and atomic renames prevent partial writes and file corruption.
- **✨ Responsive Word Wrapping & Hanging Indents:** Automatic terminal-width word wrapping with surgical hanging indents for tasks, journal entries, and multi-line notes without breaking words mid-character or misaligning checkboxes.
- **🔍 Smart Disambiguation:** Differentiates between tasks (`#t:1`) and journal entries (`#j:1`) so modifications and deletions are unambiguous.
- **⚡ In-Progress Tracking:** Notes and tasks marked with `[/]` are automatically highlighted in a dedicated dashboard view.
- **🐚 Shell Completion:** Generate completions with `worklog completion <shell>` (Zsh, Bash, Fish) — no automatic edits to shell rc files.

---

## Installation

### Option 1: Homebrew (macOS & Linux)

```bash
brew install Dedsecproject/tap/worklog
```

### Option 2: Pre-compiled Binaries (GitHub Releases)

Download the pre-compiled binary for your operating system and architecture from the [Releases](https://github.com/Dedsecproject/worklog/releases) page:
- **macOS Apple Silicon (M1/M2/M3/M4):** `worklog_*_darwin_arm64.tar.gz`
- **macOS Intel:** `worklog_*_darwin_amd64.tar.gz`
- **Linux 64-bit:** `worklog_*_linux_amd64.tar.gz`
- **Linux ARM64 / Raspberry Pi:** `worklog_*_linux_arm64.tar.gz`

Extract and move the `worklog` binary to your path:
```bash
tar -xzf worklog_*_darwin_arm64.tar.gz
sudo mv worklog /usr/local/bin/
```

### Option 3: From Source (`go install`)

```bash
go install github.com/Dedsecproject/worklog@latest
```

---

## Quick Start

### 1. Direct Journal Logging

Any bare text passed to `worklog` is instantly appended to `journal.md`:

```bash
# Zero-latency capture
worklog "Discussed microservice migration with team lead #meetings #arch"

# Or explicitly via the journal command
worklog journal "Finished database migration script"

# View recent journal entries
worklog journal

# Compose a multi-line entry in $EDITOR
worklog note
```

<p align="center">
  <img src="assets/worklog-journal.png" alt="worklog journal stream" width="100%">
</p>

### 2. Task Management

```bash
# Add a todo task (default)
worklog task "Deploy staging cluster #devops"

# Start an in-progress task
worklog task doing "Investigating memory leak"
# Or using the shortcut:
worklog doing "Investigating memory leak"

# Log an already-completed task
worklog done "Reviewed PR #142"

# View in-progress tasks
worklog doing

# View all tasks (grouped with in-progress at the top)
worklog tasks

# Cycle task state (todo -> doing -> done -> todo)
worklog task toggle 1
```

### 3. Read & Search Views

```bash
worklog today           # Today's journal entries + all in-progress & today's tasks
worklog yesterday       # Yesterday's summary
worklog day 2026-11-06  # Entries and tasks for a specific date
worklog week 7          # Last 7 days breakdown
worklog month           # Current month breakdown
worklog search "cache"  # Full-text regex search across tasks and journal
worklog tags            # List all hashtags and frequencies
worklog stats           # Metrics, active days, and completion rate

# Tag Filtering & Machine-Readable JSON
worklog tasks --tag devops      # Filter tasks by tag (supports nested tags like #devops/k8s)
worklog today --tag backend     # Filter today's items by tag
worklog tasks --json            # JSON output for Raycast, Alfred, or scripts
worklog today --json            # JSON output for today's entries and tasks
worklog search "api" --json     # Structured search results in JSON
```

<p align="center">
  <img src="assets/worklog-today.png" alt="worklog today view" width="100%">
</p>

### 4. Daily Standup

Generate a clean standup summary for Slack, Teams, or your daily notes:

```bash
worklog standup            # Print completed recently, working on today, and up next
worklog standup --copy     # Print and copy formatted Markdown to system clipboard (pbcopy/wl-copy/xclip)
worklog standup --days 3   # Include tasks completed over the last 3 days (auto-detects Monday)
```

### 5. Undo & Safety Net

Revert the last modifying operation (`rm`, `edit`, `toggle`, `archive`, or `migrate`):

```bash
worklog undo               # Restores files from snapshot taken prior to mutation
```

### 6. Data Migration

Upgrade legacy formats or consolidate older notes:

```bash
worklog migrate --dry-run  # Preview standardization changes
worklog migrate            # Upgrade legacy trailing timestamps and merge legacy worklog.md
```

### 7. Editing & Deleting

```bash
# Delete by unambiguous prefix
worklog rm j:1          # Delete journal entry #j:1
worklog rm t:1          # Delete task #t:1
worklog rm --last       # Delete the most recently logged entry

# If line numbers overlap across files, worklog prompts with an interactive menu:
worklog rm 1

# Edit in place or in $EDITOR
worklog edit j:1 "Updated note text"
worklog edit t:1        # Opens task in $EDITOR
```

### 8. Configuration, Vault Path & Editor

By default, `worklog` stores entries in `~/.local/share/worklog` (or `~/worklog/` if not present). You can easily point it to your Obsidian vault:

```bash
# View active configuration
worklog config

# Point worklog to your Obsidian vault directory
worklog config vault_path ~/Documents/ObsidianVault/worklog

# Change default editor
worklog config editor nvim

# Open config.json directly in $EDITOR
worklog config --edit

# Open vault files directly in $EDITOR
worklog open tasks      # Opens tasks.md in $EDITOR
worklog open journal    # Opens journal.md in $EDITOR

# Export entries to stdout
worklog export json     # Dump all tasks and journal entries as JSON
worklog export csv      # Export tasks and entries as CSV
```

### 9. Monthly Archive & Consolidation

Keep your active files lean while maintaining a full monthly backlog in Obsidian:

```bash
# Preview what would be consolidated
worklog archive --dry-run

# Consolidate past months into archive/YYYY-MM.md
worklog archive

# Consolidate a specific target month
worklog archive 2026-10

# Search including archives
worklog search --archive "microservices"
```

* **Automatic**: When a new month begins, `worklog` automatically rolls over past completed tasks and journal entries into `archive/YYYY-MM.md`.
* **Persistent Backlog**: Unfinished tasks (`todo [ ]` and `doing [/]`) **stay** in `tasks.md` as your active backlog so open items are never lost.

---

## License

[MIT](LICENSE) © 2026 Luis Collymoore
