# VCS CLI

==========================================================================================

**VCS CLI** is a Git-like, CLI-based version control system for notes, implemented in **Go**.  
It provides a simple, terminal-first workflow to create, edit, and track notes using snapshots and cryptographic integrity.

---

## What Is VCS CLI?

Version Control Systems (VCS) are essentially **content trackers**.  
In the same spirit, **VCS CLI** is a terminal-based **note and content tracker**.

It allows you to:

- Create and manage plain-text notes
- Automatically generate snapshots of note history
- Restore or inspect old versions
- Work in a **single long-running session** with a "current note context"
- Switch contexts quickly when working across multiple notes

---

## How Does It Work?

### Snapshots

At its core, VCS CLI uses **data snapshots**.  
A snapshot represents the exact state of a note at a given moment in time.

This lets you:

- Revisit your notes exactly as they were at any point in history
- Experiment freely while preserving backups
- Restore older versions when needed

### Cryptographic Integrity

Every snapshot is **signed with SHA-256**.  
This ensures that:

- Even the smallest change is tracked
- Your history is tamper-evident
- Snapshots are uniquely identifiable by hash

---

## Getting Started

### 1. Clone the Repository

```bash
git clone https://github.com/yourusername/vcs-cli.git
cd vcs-cli
```

### 2. Run the Program

```bash
go run main.go
```

You will be dropped into an interactive shell:

```bash
Welcome to VCS Notes Manager
vcs>
```

## Usage

Commands are available in interactive mode:

```bash
Usage: <command> [arguments]
```

### Note Management

```bash
create <file> -> Create a new note file and open for editing

view [file] -> View the latest content of a note (defaults to current note)

edit [file] -> Edit the note (append to it) (defaults to current note)

overwrite [file] -> Overwrite an existing note (defaults to current note)

list -> List all note files
```

### Snapshot Management

```bash
list_snaps [file] -> List all snapshots for a note (default is current note)

snap view <snapshot> -> View the content of a specific snapshot

snap restore <snapshot> -> Restore a note to a specific snapshot
```

### Context Management

```bash
use <file> -> Switch context manually to a note
```

The prompt updates to show the current note context:

```bash
vcs[mynote]>
```

### Utilities

```bash
help -> Show available commands

exit / quit -> Exit the session
```

## Editing Notes

When editing or creating notes, you can type multiple lines.
To save and exit editing mode, type:

```bash
xsave
```

## Storage Layout

vcs_storage/
  └── mynote/
      ├── mynote.txt        # latest version
      └── .vcs/             # snapshots as gob files

## Example Workflow

```bash
vcs> create journal
Enter note content (type 'xsave' on a new line to save):
Today I started using VCS CLI.
xsave
Note created with snapshot: 8c3a12...

vcs[journal]> edit
Existing content (edit mode):
Today I started using VCS CLI.

Type note content (type 'xsave' on a new line to save):
It works just like Git for notes!
xsave
Snapshot saved: b47f5d...

vcs[journal]> list_snaps
Snapshots for journal:
1. 8c3a12....gob
2. b47f5d....gob

vcs[journal]> snap view b47f5d...
--- Snapshot content ---
Today I started using VCS CLI.
It works just like Git for notes!
```

## Roadmap Ideas

- Snapshot diffs
- Encryption at rest
- Multimedia support

## Contributing

Contributions, issues, and feature requests are welcome!
Feel free to fork the repo and submit PRs.

## License

This project is licensed under the MIT License.
