# ctree

**`ctree`** is a cross-platform command-line tool written in Go for exploring and managing directory structures. It displays directories and files in a clean, readable tree format, and provides commands for common filesystem operations.

The goal of `ctree` is to make navigating and understanding a project directory quick and convenient from the terminal—on both **Windows and Linux**.

> **Project status:** Under active development. Some behavior and command options may change as the project evolves.

## Features

- **Directory tree:** Display a structured, readable view of a directory.
- **Filtering:** Exclude matching paths, control traversal depth, include hidden entries, and show directories only.
- **File sizes:** Optionally display file-size information in tree output.
- **Export:** Save the rendered tree to a text file.
- **Search:** Find files and directories by name.
- **Filesystem operations:** Create, delete, edit, rename, and view files or directories.
- **Interactive TUI:** Use an interactive terminal interface for browsing and common operations.
- **Cross-platform:** Designed for Windows and Linux.

## Installation

### Option 1: Install with Go

If you have a compatible Go toolchain installed and the repository is published, run:

```bash
go install github.com/iamchitta07/ctree@latest
```

Make sure Go's binary installation directory is included in your `PATH`.

Typical locations:

- **Windows:** `%USERPROFILE%\go\bin`
- **Linux:** `$HOME/go/bin`

Open a new terminal after updating `PATH`, then verify:

```bash
ctree --help
```

### Option 2: Build from source

Clone the repository:

```bash
git clone https://github.com/iamchitta07/ctree.git
cd ctree
```

Build for your current operating system:

```bash
go build -o ctree .
```

On Windows, create `ctree.exe`:

```powershell
go build -o ctree.exe .
```

To run the program from any directory, place the resulting executable in a directory that is included in your system's `PATH`.

### Cross-compilation

Build a binary for a specific target from a Go development environment:

**Windows (64-bit):**

```bash
GOOS=windows GOARCH=amd64 go build -o ctree.exe .
```

**Linux (64-bit):**

```bash
GOOS=linux GOARCH=amd64 go build -o ctree .
```

**Linux (ARM64):**

```bash
GOOS=linux GOARCH=arm64 go build -o ctree .
```

For PowerShell, set the environment variables before building:

```powershell
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -o ctree.exe .
```

These commands produce target-platform binaries; test the resulting executable on the target operating system before distributing a release.

## Usage

Run `ctree --help` to see the commands and options available in your installed version.

### Display a directory tree

Display the current working directory:

```bash
ctree tree
```

Display a specific directory:

```bash
ctree tree ./src
```

Limit traversal depth:

```bash
ctree tree --depth 2
```

Include hidden entries:

```bash
ctree tree --all
```

Display directories only:

```bash
ctree tree --dirs-only
```

Display file sizes:

```bash
ctree tree --size
```

Exclude matching paths:

```bash
ctree tree --exclude node_modules --exclude .git
```

Export the tree to a text file:

```bash
ctree tree --export
```

Choose an output filename:

```bash
ctree tree --export --output project-tree.txt
```

> The exact available flags and their defaults are shown by `ctree tree --help`.

### Set a target directory

The persistent `--path` (or `-p`) option selects the directory used as the command's root:

```bash
ctree --path ./my-project tree
```

### Other commands

The project also provides commands for these workflows:

| Command | Purpose |
| --- | --- |
| `find` | Search for files and directories by name |
| `create` | Create a file or directory |
| `delete` | Delete a file or directory |
| `edit` | Edit a file |
| `rename` | Rename a file or directory |
| `view` | View a file |
| `tui` | Open the interactive terminal interface |

Use each command's help output for its current arguments and flags. For example:

```bash
ctree find --help
ctree create --help
ctree tui --help
```

## Running `ctree` from any directory

To invoke `ctree` without typing its full executable path:

1. Build or install the executable.
2. Move it into a dedicated directory for command-line tools.
3. Add that directory to your operating system's `PATH`.
4. Open a new terminal and run `ctree`.

When no target path is supplied, the tool uses the current working directory as its starting point. The executable's installation directory and the directory being inspected are independent.

## Development

### Requirements

- Go 1.22 or later (use the version required by the current `go.mod` if it is newer).
- Git.

### Get the source

```bash
git clone https://github.com/iamchitta07/ctree.git
cd ctree
```

### Format, test, and vet

```bash
gofmt -w .
go test ./...
go vet ./...
```

For race detection:

```bash
go test -race ./...
```

### Build

```bash
go build ./...
```

Please run the tests and checks relevant to your changes before opening a pull request.

## Contributing

Contributions are welcome! You are free to use, study, modify, and distribute this project under the terms of the MIT License.

A good contribution workflow:

1. Fork the repository.
2. Create a feature branch.
3. Make a focused change.
4. Add or update tests where appropriate.
5. Run formatting, tests, and static analysis.
6. Open a pull request describing the change and its motivation.

Please keep changes focused and maintain the existing project structure and cross-platform behavior. For filesystem-related changes, consider path traversal, symbolic links, permissions, and platform-specific path semantics.

If you find a bug or have an idea, open an issue with steps to reproduce it or a clear description of the proposed improvement.

## Project structure

The codebase is organized around a separation of responsibilities:

- `cmd/` — command-line command definitions and CLI configuration.
- `internal/fs/` — filesystem traversal, search, and file operations.
- `internal/render/` — tree output formatting.
- `internal/tui/` — interactive terminal user interface.
- `main.go` — application entry point.

The exact structure may evolve as development continues.

## License

This project is licensed under the **MIT License**. See the [`LICENSE`](LICENSE) file for details.

## Author

**Chittajit Nath**  
BTech CSE, NIT Durgapur

---

If `ctree` is useful to you, consider starring the repository and contributing improvements.
