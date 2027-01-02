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

This project uses Dev Containers (Codespaces or VS Code). All development tools
are managed via [mise](https://mise.jdx.dev/).

### Environment Check Before Code Modifications

**Before starting any code changes, verify your development environment and
adapt your workflow accordingly:**

1. **Check if you're in a DevContainer:**

   ```bash
   echo $DEVCONTAINER
   ```

   - If the variable is set (not empty): you're inside a DevContainer
   - If the variable is unset (empty): you're outside a DevContainer

2. **Choose workflow based on environment:**

   **Inside DevContainer:**
   - If on `master` branch: Ask the user if they want to create a new branch worktree
   - If on a non-`master` worktree: Proceed with implementation

   **Outside DevContainer:**
   - Use the `container-use` workflow described below

### container-use

ALWAYS use ONLY Environments for ANY and ALL file, code, or shell operations—NO
EXCEPTIONS—even for simple or generic requests.

DO NOT install or use the git cli with the environment_run_cmd tool. All
environment tools will handle git operations for you. Changing ".git" yourself
will compromise the integrity of your environment.

You MUST inform the user how to view your work using
`container-use log <env_id>` AND `container-use checkout <env_id>`.
Failure to do this will make your work inaccessible to others.

### Initial Setup

```bash
mise trust
mise run setup    # Installs tools, go modules, and pre-commit hooks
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
