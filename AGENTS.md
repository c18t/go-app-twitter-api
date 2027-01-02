# AGENTS.md

This file provides guidance to AI assistants (Claude Code and other agents) when
working with code in this repository.

This file focuses on **practical commands and development workflows**.

## OpenSpec

Use OpenSpec to plan new capabilities, breaking changes, and architecture
changes before writing code. The CLI is pinned to an exact version in
`package.json`.

- `openspec/config.yaml` holds the project constraints that OpenSpec passes to
  every artifact. Put project-specific rules there.
- `/openspec-explore`, `/openspec-propose`, `/openspec-apply-change`, and
  `/openspec-archive-change` are the main workflows. They live in
  `.agents/skills/`, and `.claude/skills/` links to them.
- Do not edit `.agents/skills/openspec*`. `openspec update` replaces them.
- After changing the pinned version, run `pnpm install` and `openspec update`,
  then commit the result.

## Development Environment

All development tools are managed via [mise](https://mise.jdx.dev/). You can work
either directly on the host or inside the Dev Container (Codespaces or VS Code).

### Working in a Git Worktree

Do not change files directly on `main`. Work on a branch in its own git
worktree, both on the host and inside the Dev Container:

- If you are already in a non-`main` worktree, continue there.
- If you are on `main`, create a worktree before changing any files. If your
  tools or the user already manage worktrees, follow that instead:

  ```bash
  git worktree add ../<directory> -b <branch> main
  ```

Run the initial setup below in every new worktree, because `node_modules` is not
shared between worktrees. `mise trust` in the main checkout also covers its
worktrees. If neither is trusted, tools started by the pre-commit hook fail with
"Config files ... are not trusted".

### Initial Setup

```bash
mise trust
mise run setup    # Installs tools, go modules, and pre-commit hooks
```

Commits are not checked until the pre-commit hook is installed, and nothing
warns you about it. Confirm that the hook exists before the first commit:

```bash
test -f "$(git rev-parse --git-path hooks/pre-commit)" || mise run setup:pre-commit
```

### Upgrading Go

Update `go` in both `mise.toml` and `go.mod`, then rebuild the `go:` tools.
mise keeps the binaries built with the old Go, and tools such as `staticcheck`
and `govulncheck` can fail to analyze code for the new version:

```bash
mise install
mise ls --current | awk '$1 ~ /^go:/ { print $1 }' | xargs mise install --force
```

### Essential Commands

**Building:**

```bash
mise run build    # or: mise run b
make              # Direct make invocation
make debug        # Build with debug symbols to /tmp
```

**Testing:**

```bash
# Run all tests
go test ./...

# Run specific package tests with verbose output
go test -v ./path/to/package

# Run tests with coverage
go test -cover ./...

# Verify build before committing
mise run build
```

**Code Quality:**

**IMPORTANT**: When you modify files, you MUST run the appropriate linters to
check for errors before committing:

**For Go files** (`**/*.go`):

```bash
staticcheck ./...
```

This ensures that Go code follows best practices and maintains consistency
across the project.

**For Markdown files** (any `.md` file):

```bash
markdownlint-cli2 "**/*.md"
```

This validates Markdown formatting and ensures documentation consistency.

**Run all linters:**

```bash
pre-commit run --all-files  # Run all linters and formatters
```

**Release:**

```bash
mise run release  # Build release binaries with goreleaser (snapshot mode)
```

## Architecture

gatapi is a Clean Architecture CLI using Cobra for command handling
and samber/do for dependency injection.

### Layer Structure

```text
gatapi/
  ├── main.go           # Entry point
  └── cmd/              # Cobra command definitions
      └── *_invoker.go  # Command invokers that wire DI to Cobra RunE
internal/
  ├── adapter/
  │   ├── controller/   # Adapts Cobra commands to use cases
  │   ├── gateway/      # Talks to X, the browser and the OAuth callback
  │   ├── presenter/    # Formats use case output
  │   └── repository/   # Keeps the OAuth token on disk
  ├── usecase/
  │   ├── port/         # Use case interfaces and DTOs
  │   └── interactor/   # Use case implementations
  ├── inject/           # DI container setup per command
  └── core/             # Shared types and XDG config loading
```

### Data Flow

1. **gatapi/cmd/\*\_invoker.go** creates controller via DI
2. **Controller** receives Cobra command/args, calls UseCase via Bus
3. **UseCaseBus** routes input to appropriate Interactor
4. **Interactor** processes logic, sends output to Presenter
5. **Presenter** formats and displays result

### Adding New Commands

Use scaffdog to generate boilerplate:

```bash
(cd gatapi && cobra-cli add <command-name>)
scaffdog generate command --answer "name:<command-name>" --answer "usecase:command"
gofmt -w .
```

This generates all layers:

- `gatapi/cmd/<command>_invoker.go` - DI wiring
- `internal/adapter/controller/<command>.go` - Controller
- `internal/usecase/port/<command>.go` - Port interfaces and DTOs
- `internal/usecase/interactor/<command>.go` - Use case implementation
- `internal/adapter/presenter/<command>.go` - Output presenter
- `internal/inject/<command>.go` - DI configuration

Wire the command in `gatapi/cmd/<command>.go`:

```go
func init() {
    commandCmd.RunE = createCommandCommand()
    rootCmd.AddCommand(commandCmd)
}
```

### Dependency Injection

Each command has its own DI scope (cloned from base):

```go
// internal/inject/command.go
var InjectorCommand = AddCommandProvider()

func AddCommandProvider() *do.RootScope {
    var i = Injector.Clone()  // Clone base injector
    do.Provide(i, controller.NewCommandController)
    do.Provide(i, port.NewCommandUseCaseBus)
    do.Provide(i, interactor.NewCommandInteractor)
    do.Provide(i, presenter.NewCommandPresenter)
    return i
}
```

Base services go in `internal/inject/000_inject.go`.

### Key Patterns

- **UseCaseBus**: Type-switches input DTOs to route to correct use case
- **Presenter**: Handles both success (Complete) and error (Suspend) cases
- **Controller Params**: Struct to hold command flags/parameters
- **Cobra Integration**: Controllers implement `core.Controller` interface
  with `Exec(cmd, args) error` method

## Build Configuration

- **Makefile**: Uses git describe for version, builds to `bin/` directory
- **.goreleaser.yaml**: Cross-platform release builds (Linux, Windows, macOS)
- **Version injection**: `main.version` is set via ldflags during build
