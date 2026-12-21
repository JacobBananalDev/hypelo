# Contributing to Hypelo

Thank you for your interest in contributing to Hypelo.

Hypelo is an open-source, lightweight development toolkit for building modern web applications with Go and HTMX. Contributions that improve functionality, performance, documentation, reliability, and developer experience are welcome.

## Development Principles

Hypelo follows a set of core development principles:

- Prefer simplicity over complexity.
- Follow idiomatic Go practices.
- Prefer the Go standard library whenever practical.
- Minimize external dependencies.
- Maintain cross-platform compatibility.
- Prioritize performance and maintainability.
- Avoid premature abstractions.
- Keep contributions focused and incremental.
- Maintain a lightweight, native Go development workflow.

## Getting Started

### Prerequisites

- Go 1.27.5 or later
- Git
- A code editor of your choice

Hypelo does not require Node.js, npm, Docker, Guix, Nix, or external task runners for development.

### Clone the Repository

```bash
git clone https://github.com/JacobBananalDev/hypelo.git
cd hypelo
```

External contributors should fork the repository and clone their fork.

## Development Tracking

Hypelo uses GitHub Issues and Milestones to organize development.

- [Issues](https://github.com/JacobBananalDev/hypelo/issues)
- [Milestones](https://github.com/JacobBananalDev/hypelo/milestones)
- [Pull Requests](https://github.com/JacobBananalDev/hypelo/pulls)

Before beginning development:

1. Review existing issues to avoid duplicate work.
2. Identify an existing issue or create a new one.
3. Discuss significant architectural changes before implementation.
4. Confirm the scope and acceptance criteria.
5. Create a dedicated development branch.

GitHub Issues and Milestones are the source of truth for development tasks and release planning.

## Branch Naming

Use descriptive branch names associated with a GitHub issue.

### Format

```text
<type>/gh-<issue-number>/<description>
```

### Examples

```text
chore/gh-1/project-foundation
feat/gh-2/initialize-cli
fix/gh-12/handle-invalid-command
docs/gh-15/update-installation-guide
test/gh-18/add-cli-tests
refactor/gh-21/simplify-command-dispatch
```

### Branch Types

| Type | Purpose |
| --- | --- |
| `feat` | New functionality |
| `fix` | Bug fixes |
| `docs` | Documentation |
| `refactor` | Internal code improvements |
| `test` | Automated tests |
| `perf` | Performance improvements |
| `chore` | Repository maintenance |
| `ci` | Continuous integration |
| `build` | Build system changes |

## Commit Messages

Hypelo follows the Conventional Commits specification.

### Format

```text
<type>(<optional-scope>): <description>
```

### Examples

```text
feat(cli): add command dispatching
fix(cli): handle unknown commands
docs: update development roadmap
test(cli): add argument parsing tests
refactor(watcher): simplify event processing
perf(build): reduce compilation overhead
chore: configure gitignore
ci: configure Go validation workflow
```

Commits should:

- Represent a single meaningful change.
- Use clear and concise descriptions.
- Avoid unrelated modifications.
- Remain focused on the associated issue.
- Pass relevant validation checks whenever practical.

## Code Style

All Go code should follow established Go conventions.

- Format code using `gofmt` or `go fmt`.
- Use meaningful names for packages, functions, types, and variables.
- Handle errors explicitly.
- Provide actionable error messages.
- Prefer straightforward control flow.
- Avoid unnecessary interfaces and abstractions.
- Avoid global mutable state where practical.
- Document exported identifiers when appropriate.
- Use comments to explain intent rather than restate implementation details.

## Architecture

Hypelo maintains clear boundaries between its CLI, application scaffolding, development server, file watching, process management, and build functionality.

New packages should be introduced only when required.

Architectural changes should align with the project's development principles and documented design.

Refer to [Architecture](docs/architecture.md) for additional information.

## Dependencies

Hypelo prioritizes the Go standard library.

Before introducing an external dependency, consider:

- Whether the standard library provides sufficient functionality.
- The dependency's maintenance and reliability.
- Cross-platform compatibility.
- Licensing.
- Security implications.
- Performance and transitive dependency overhead.

New dependencies should have a clear justification.

## Testing

Hypelo uses Go's standard testing package.

Contributions should include appropriate tests for new functionality and bug fixes.

Testing guidelines:

- Prefer table-driven tests where appropriate.
- Cover expected behavior and relevant edge cases.
- Test invalid inputs and error conditions.
- Use temporary directories for filesystem operations.
- Avoid dependencies on machine-specific configurations.
- Keep tests deterministic.
- Include integration tests when multiple components interact.

## Local Validation

Once the Go module and source packages have been initialized, run the following commands before submitting code changes.

### Formatting

```bash
go fmt ./...
```

### Static Analysis

```bash
go vet ./...
```

### Unit and Integration Tests

```bash
go test ./...
```

### Test Coverage

```bash
go test -cover ./...
```

### Race Detection

When relevant and supported by the development environment:

```bash
go test -race ./...
```

### Build Validation

```bash
go build ./...
```

Documentation-only changes should be reviewed for formatting, accuracy, and valid links.

Check for whitespace errors before committing:

```bash
git diff --check
```

## Pull Requests

Pull requests should be focused, descriptive, and associated with a GitHub issue.

Before opening a pull request:

- Ensure the implementation satisfies the issue's acceptance criteria.
- Run the relevant validation commands.
- Add or update tests where appropriate.
- Update affected documentation.
- Remove unrelated changes.
- Review the complete diff.

### Pull Request Description

Include the following information:

```markdown
## Overview

Describe the purpose of the change.

## Changes

- Summarize the relevant changes.

## Validation

- Describe the validation performed.

## Related Issue

Closes #<issue-number>
```

Pull requests should preserve a clear and meaningful development history.

## Reporting Bugs

When reporting a bug, provide:

- A clear description of the issue.
- Steps to reproduce.
- Expected behavior.
- Actual behavior.
- Hypelo version, if applicable.
- Go version.
- Operating system.
- Relevant logs or error messages.

Do not include credentials, access tokens, or other sensitive information.

## Feature Requests

Feature requests should describe:

- The problem being addressed.
- The proposed functionality.
- The expected developer experience.
- Potential benefits and tradeoffs.
- Alternative approaches, if applicable.

Features should align with Hypelo's goal of providing a lightweight, Go-first web development experience.

## Documentation

Documentation is maintained alongside the source code.

Update relevant documentation whenever changes affect functionality, architecture, configuration, or developer workflows.

Project documentation:

- [README](README.md)
- [Architecture](docs/architecture.md)
- [Roadmap](docs/roadmap.md)

## License

By contributing to Hypelo, you agree that your contributions will be licensed under the project's [MIT License](LICENSE).

---

Build with Go. Keep it simple.