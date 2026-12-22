# Hypelo Development Roadmap

## Overview

Hypelo is an open-source, Go-first development toolkit designed to simplify building modern web applications with Go and HTMX.

This roadmap outlines the project's development direction, planned capabilities, release objectives, and long-term vision.

Hypelo follows an incremental development approach, prioritizing a strong foundation before introducing advanced functionality.

## Development Philosophy

Hypelo development is guided by the following principles:

- Prefer simplicity over complexity.
- Build incrementally through focused releases.
- Maintain a lightweight, native Go development workflow.
- Minimize external dependencies.
- Follow idiomatic Go practices.
- Prioritize performance, reliability, and developer experience.
- Maintain cross-platform compatibility.
- Introduce abstractions only when justified.
- Preserve application independence.
- Encourage open-source collaboration.

## Release Overview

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

Release scope and priorities may change based on implementation experience, technical requirements, and community feedback.

---

## v0.1.0 — Project Foundation and CLI Scaffolding

**Status:** In Progress

### Objective

Establish a maintainable, testable, and extensible foundation for Hypelo.

### Planned Deliverables

- Repository organization.
- Project branding.
- Project documentation.
- Contribution guidelines.
- Architecture documentation.
- GitHub Copilot instructions.
- GitHub Issues and Milestones workflow.
- Go module initialization.
- CLI executable entry point.
- Command parsing and dispatching.
- Help command and usage output.
- Version command.
- CLI error handling and exit codes.
- Unit and integration tests.
- GitHub Actions continuous integration.
- Initial GitHub release.

### Expected Developer Experience

```bash
hypelo
hypelo help
hypelo --help
hypelo version
hypelo --version
```

### Completion Criteria

- The repository foundation is documented.
- Hypelo can be installed using native Go tooling.
- Supported CLI commands behave consistently.
- Invalid commands return actionable errors.
- Automated tests pass.
- Continuous integration validates supported operating systems.
- The v0.1.0 release is published.

### Out of Scope

- Application generation.
- Development server.
- File watching.
- Automatic browser reload.
- Production application builds.
- Advanced configuration.

---

## v0.2.0 — Application Scaffolding

**Status:** Planned

### Objective

Enable developers to create functional Go and HTMX applications using a single command.

### Planned Deliverables

- `hypelo create` command.
- Embedded starter application templates.
- Application name validation.
- Destination directory validation.
- Safe file generation.
- Go module generation.
- Basic HTTP server template.
- HTML template integration.
- HTMX integration.
- Plain CSS styling.
- Generated application documentation.
- Scaffolding tests.

### Expected Developer Experience

```bash
hypelo create my-app
cd my-app
go run .
```

### Proposed Application Structure

```text
my-app/
├── main.go
├── templates/
│   └── index.html
├── static/
│   └── css/
│       └── style.css
├── .gitignore
├── README.md
└── go.mod
```

### Completion Criteria

- Developers can generate a functional application.
- Generated applications compile and run using native Go commands.
- Existing files are not silently overwritten.
- Generated applications do not require Hypelo at runtime.
- Scaffolding functionality is covered by automated tests.

---

## v0.3.0 — Development Server

**Status:** Planned

### Objective

Provide a unified local development command for running Go applications.

### Planned Deliverables

- `hypelo dev` command.
- Project validation.
- Application compilation and startup.
- Child process lifecycle management.
- Standard output and error forwarding.
- Development server address configuration.
- Graceful shutdown.
- Application startup error handling.
- Development server integration tests.

### Expected Developer Experience

```bash
hypelo dev
```

### Completion Criteria

- Hypelo can start and manage a supported Go application.
- Developers receive clear startup and runtime output.
- Application failures are reported appropriately.
- Child processes are cleaned up during shutdown.
- Development server functionality is validated across supported operating systems.

---

## v0.4.0 — File Watching and Backend Recompilation

**Status:** Planned

### Objective

Automatically detect application changes and rebuild the Go backend when necessary.

### Planned Deliverables

- Cross-platform filesystem watching.
- Recursive directory monitoring where required.
- File change classification.
- Configurable ignored paths.
- Filesystem event debouncing.
- Automatic Go backend recompilation.
- Application process restart.
- Compilation error reporting.
- Recovery following failed compilations.
- File watching and process lifecycle tests.

### Expected Developer Experience

```text
hypelo dev

Application started.
Watching project files...

Change detected: main.go
Rebuilding application...
Application restarted.
```

### Completion Criteria

- Supported source file changes are detected.
- Rapid consecutive changes do not trigger excessive rebuilds.
- Go source changes trigger recompilation.
- Failed compilations produce actionable errors.
- Development can continue after compilation errors are corrected.
- Application processes are managed without leaving unnecessary background processes.

---

## v0.5.0 — Live Reload

**Status:** Planned

### Objective

Provide automatic browser refresh when application resources change.

### Planned Deliverables

- Browser reload notification service.
- Development-only browser integration.
- Automatic HTML template refresh.
- Automatic static asset refresh.
- Browser reload following successful backend recompilation.
- Browser reconnection handling.
- Multiple browser session support.
- Live reload integration tests.

Server-Sent Events are the proposed initial communication mechanism.

### Expected Developer Experience

```text
hypelo dev

Application started.
Live reload enabled.

Change detected: templates/index.html
Browser reload triggered.
```

### Completion Criteria

- Browsers automatically refresh after supported file changes.
- Reload notifications are delivered when application resources are ready.
- Failed backend compilations do not trigger unnecessary reloads.
- Browser connections recover from temporary interruptions.
- Development-only reload functionality is excluded from production execution.

---

## v0.6.0 — Production Builds

**Status:** Planned

### Objective

Enable developers to compile and locally preview production-ready Go applications.

### Planned Deliverables

- `hypelo build` command.
- `hypelo preview` command.
- Production build configuration.
- Build output management.
- Static asset handling.
- Production compilation error reporting.
- Local production build execution.
- Build and preview integration tests.

### Expected Developer Experience

```bash
hypelo build
hypelo preview
```

### Completion Criteria

- Supported applications compile successfully for production.
- Build artifacts are generated in a predictable location.
- Production builds exclude development-only functionality.
- Production binaries do not require Hypelo at runtime.
- Developers can preview supported production builds locally.

---

## v0.7.0 — Configuration and Diagnostics

**Status:** Planned

### Objective

Provide flexible project configuration and actionable development environment diagnostics.

### Planned Deliverables

- Project configuration support.
- Sensible configuration defaults.
- Configuration validation.
- Configuration precedence rules.
- Development server configuration.
- File watching configuration.
- Build output configuration.
- `hypelo doctor` command.
- Go toolchain validation.
- Project structure validation.
- Actionable diagnostic messages.

### Expected Developer Experience

```bash
hypelo doctor
```

### Proposed Diagnostic Output

```text
Checking development environment...

[OK] Go installation
[OK] Project configuration
[OK] Application entry point
[OK] Required development resources

Environment is ready.
```

### Completion Criteria

- Developers can customize supported project settings.
- Invalid configuration produces meaningful errors.
- Common environment issues can be diagnosed.
- Default workflows remain functional without mandatory configuration files.

The configuration format will be determined during implementation.

---

## v0.8.0 — Component Generation

**Status:** Planned

### Objective

Improve development productivity through reusable application component generation.

### Planned Deliverables

- `hypelo generate` command.
- HTML component generation.
- Page template generation.
- HTTP handler generation.
- Reusable generation templates.
- Component name validation.
- Safe file generation.
- Component generation tests.

### Expected Developer Experience

```bash
hypelo generate component navbar
hypelo generate page dashboard
hypelo generate handler users
```

### Completion Criteria

- Developers can generate supported application components.
- Generated components follow documented Go and HTML conventions.
- Existing application files are protected from unintended overwrites.
- Generated components remain customizable and framework-independent.

---

## v0.9.0 — Developer Experience Improvements

**Status:** Planned

### Objective

Refine Hypelo's usability, performance, reliability, and development tooling before the stable release.

### Planned Deliverables

- Improved CLI output.
- Improved error messages.
- HTMX request diagnostics.
- Development request logging.
- Startup performance improvements.
- File watching performance improvements.
- Backend recompilation optimization.
- Improved documentation.
- Additional example applications.
- Expanded cross-platform testing.
- Dependency and security reviews.

### Completion Criteria

- Common development workflows are reliable.
- Development errors are straightforward to diagnose.
- Performance improvements are supported by measurements.
- Documentation covers supported functionality.
- Known release-blocking issues are resolved.

---

## v1.0.0 — Stable Release

**Status:** Planned

### Objective

Deliver a stable, documented, and reliable development toolkit for Go and HTMX applications.

### Planned Deliverables

- Stable CLI command structure.
- Documented configuration behavior.
- Reliable application scaffolding.
- Integrated development server.
- Automatic backend recompilation.
- Automatic browser reload.
- Production builds.
- Component generation.
- Environment diagnostics.
- Comprehensive documentation.
- Example applications.
- Cross-platform release validation.
- Compatibility and versioning guidelines.

### Completion Criteria

- Core development workflows are stable.
- Supported CLI behavior is documented.
- Automated tests and continuous integration pass.
- Supported operating systems are validated.
- Release-blocking defects are resolved.
- Installation and upgrade workflows are documented.
- The v1.0.0 release is published.

---

## Long-Term Vision

Beyond the initial stable release, Hypelo may explore additional capabilities based on developer demand and community feedback.

Potential areas include:

- Advanced HTMX development tools.
- Browser-based development diagnostics.
- Request and response inspection.
- Improved development error overlays.
- Custom application templates.
- Extensible component generators.
- Multi-application development workflows.
- Build caching.
- Development performance profiling.
- Editor integrations.
- Additional deployment tooling.
- Optional plugin or extension mechanisms.

These capabilities are exploratory and are not commitments to future releases.

## Non-Goals

Hypelo does not currently aim to:

- Replace the Go programming language or standard library.
- Replace existing Go web frameworks.
- Replace HTMX.
- Introduce a proprietary component language.
- Require a JavaScript package manager.
- Require containerized development.
- Introduce a mandatory external build system.
- Provide production hosting infrastructure.
- Restrict developers to a specific application architecture.

## Versioning

Hypelo intends to follow Semantic Versioning.

```text
MAJOR.MINOR.PATCH
```

| Version Type | Purpose |
| --- | --- |
| Major | Incompatible changes to the public interface. |
| Minor | Backward-compatible functionality. |
| Patch | Backward-compatible bug fixes. |

During initial development under v0.x, CLI commands, configuration, and architectural decisions may change without maintaining full backward compatibility.

Stable compatibility expectations will be established before v1.0.0.

## Development Tracking

GitHub Issues and Milestones are the source of truth for implementation tasks, acceptance criteria, and release scope.

- [GitHub Issues](https://github.com/JacobBananalDev/hypelo/issues)
- [GitHub Milestones](https://github.com/JacobBananalDev/hypelo/milestones)
- [GitHub Releases](https://github.com/JacobBananalDev/hypelo/releases)

Individual development tasks should not be duplicated as separate documentation files.

## Roadmap Changes

This roadmap is a living document.

Release priorities may change based on:

- Technical discoveries.
- Implementation complexity.
- Developer feedback.
- Community contributions.
- Performance considerations.
- Security requirements.
- Changes in the Go and HTMX ecosystems.

Significant roadmap changes should be discussed through GitHub Issues.

## Related Documentation

- [Project Overview](../README.md)
- [Architecture](architecture.md)
- [Contribution Guidelines](../CONTRIBUTING.md)

---

Build with Go. Keep it simple.