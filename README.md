<p align="center">
  <img src="assets/branding/hypelo-banner.png" alt="Hypelo" width="600">
</p>

<p align="center">
  <strong>Fast, lightweight web development with Go and HTMX.</strong>
</p>

<p align="center">
  <a href="#overview">Overview</a> ·
  <a href="#features">Features</a> ·
  <a href="#developer-experience">Developer Experience</a> ·
  <a href="#roadmap">Roadmap</a> ·
  <a href="#contributing">Contributing</a>
</p>

---

## Overview

Hypelo is a lightweight, Go-first development toolkit designed to simplify building modern web applications with Go and HTMX.

Inspired by the developer experience of Vite, Hypelo aims to provide a unified development workflow for application scaffolding, local development, automatic browser reload, backend recompilation, and production builds.

By embracing server-rendered HTML, native Go tooling, and minimal JavaScript, Hypelo aims to make web development simpler without sacrificing performance, flexibility, or developer experience.

> **Project Status:** Hypelo is currently in early development and working toward its initial v0.1.0 release. The executable currently prints a startup message; the features and CLI commands described below are planned.

## Why Hypelo?

Modern web development often introduces complex toolchains, extensive dependencies, and multiple development environments.

Hypelo takes a different approach:

- **Go-first** — Built around the Go ecosystem and native tooling.
- **Lightweight** — Minimal dependencies and development overhead.
- **Fast** — Designed for responsive and efficient development workflows.
- **Cross-platform** — Designed to support Linux, macOS, and Windows.
- **Simple** — No mandatory Node.js, npm, or containerized development environments.
- **Flexible** — Works without imposing a restrictive application framework.
- **Open Source** — Built openly with community collaboration in mind.

Hypelo is not intended to replace existing Go web frameworks. Instead, it aims to improve the development experience around them.

## Features

The following features represent Hypelo's planned capabilities.

| Feature | Description |
| --- | --- |
| Application Scaffolding | Generate ready-to-develop Go and HTMX applications. |
| Development Server | Start and manage a local development environment. |
| File Watching | Detect changes to source files, templates, and static assets. |
| Live Reload | Automatically refresh the browser when application files change. |
| Backend Recompilation | Rebuild and restart Go applications when backend code changes. |
| Production Builds | Generate production-ready application binaries. |
| Component Generation | Scaffold reusable templates and application components. |
| Environment Diagnostics | Identify development environment and configuration issues. |
| HTMX Developer Tools | Improve visibility into HTMX requests and application behavior. |

## Developer Experience

Hypelo aims to provide a straightforward command-line workflow from project creation to production deployment.

### Installation

The intended installation method following the initial release:

```bash
go install github.com/JacobBananalDev/hypelo/cmd/hypelo@latest
```

### Create an Application

```bash
hypelo create my-app
cd my-app
```

### Start Development

```bash
hypelo dev
```

### Build for Production

```bash
hypelo build
```

### Preview a Production Build

```bash
hypelo preview
```

These commands illustrate the intended developer experience and are not currently available.

## CLI Reference

| Command | Description |
| --- | --- |
| `hypelo create` | Scaffold a new application. |
| `hypelo dev` | Start the development environment. |
| `hypelo build` | Build an application for production. |
| `hypelo preview` | Preview a production build locally. |
| `hypelo doctor` | Diagnose development environment issues. |
| `hypelo generate` | Generate application components. |
| `hypelo version` | Display the installed Hypelo version. |
| `hypelo help` | Display available commands and usage information. |

All commands listed above are currently planned.

## Technology Stack

- [Go](https://go.dev/) — Core tooling, CLI, and backend development.
- [HTMX](https://htmx.org/) — Interactive, server-driven web applications.
- HTML — Server-rendered templates and application structure.
- CSS — Lightweight, framework-independent styling.
- JavaScript — Minimal client-side functionality where necessary.

## Development

Hypelo follows a lightweight, native Go development workflow.

The project prioritizes idiomatic Go, minimal dependencies, cross-platform compatibility, maintainability, and incremental development.

### Prerequisites

- Go 1.27.5 or later
- Git

No additional development environment or external task runner is required.

### Clone the Repository

```bash
git clone https://github.com/JacobBananalDev/hypelo.git
cd hypelo
```

### Build and Run

The executable entry point is `cmd/hypelo/main.go`. Run it directly or build a local executable using native Go tooling:

```bash
go run ./cmd/hypelo
go build ./cmd/hypelo
```

The executable currently prints `Hello, Hypelo!`. Command parsing and dispatch are not yet implemented.

See the [local validation commands](CONTRIBUTING.md#local-validation) for formatting, tests, and static analysis.

### Development Workflow

Development is organized through GitHub Issues and Milestones. Each change should have a focused scope, clear acceptance criteria, and appropriate validation.

- [GitHub Issues](https://github.com/JacobBananalDev/hypelo/issues)
- [GitHub Milestones](https://github.com/JacobBananalDev/hypelo/milestones)
- [Pull Requests](https://github.com/JacobBananalDev/hypelo/pulls)

For additional information, refer to the [Contribution Guidelines](CONTRIBUTING.md).

## Roadmap

Hypelo is being developed incrementally through focused releases.

| Version | Milestone | Status |
| --- | --- | --- |
| v0.1.0 | Project Foundation and CLI Scaffolding | In Progress |
| v0.2.0 | Application Scaffolding | Planned |
| v0.3.0 | Development Server | Planned |
| v0.4.0 | File Watching and Backend Recompilation | Planned |
| v0.5.0 | Live Reload | Planned |
| v0.6.0 | Production Builds | Planned |
| v0.7.0 | Configuration and Diagnostics | Planned |
| v0.8.0 | Component Generation | Planned |
| v0.9.0 | Developer Experience Improvements | Planned |
| v1.0.0 | Stable Release | Planned |

The roadmap is subject to change as the project evolves.

See the [Development Roadmap](docs/roadmap.md) for additional details.

## Documentation

| Document | Description |
| --- | --- |
| [Architecture](docs/architecture.md) | System design, architectural decisions, and package responsibilities. |
| [Roadmap](docs/roadmap.md) | Planned features, milestones, and release direction. |
| [Contributing](CONTRIBUTING.md) | Contribution guidelines and development workflow. |

## Contributing

Contributions, feedback, bug reports, and feature suggestions are welcome.

Whether you are interested in improving documentation, implementing features, reviewing architectural decisions, or reporting issues, your contributions are appreciated.

Please review the [Contribution Guidelines](CONTRIBUTING.md) before submitting a pull request.

## License

Hypelo is open-source software distributed under the terms described in the [LICENSE](LICENSE) file.

---

<p align="center">
  <strong>Build with Go. Keep it simple.</strong>
</p>
