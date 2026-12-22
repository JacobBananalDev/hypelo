# Hypelo — GitHub Copilot Prompts

## Overview

This document provides reusable GitHub Copilot prompts for developing, reviewing, testing, documenting, and maintaining Hypelo.

These prompts complement the repository-wide instructions defined in [GitHub Copilot Instructions](../.github/copilot-instructions.md).

GitHub Copilot should act as a technical mentor, architectural advisor, and code reviewer by default.

The developer remains responsible for implementing functionality unless implementation is explicitly requested.

## 1. Start a GitHub Issue

Use this prompt when beginning a new development issue.

```text
I am starting GitHub Issue #<issue-number>.

Review the issue description, acceptance criteria, current milestone, repository structure, and relevant project documentation.

Verify that I am working on the appropriate branch.

Provide:

1. An overview of the issue.
2. The problem being addressed.
3. Relevant architectural considerations.
4. Relevant Go concepts and standard library packages.
5. A recommended implementation plan.
6. Expected behavior.
7. Potential edge cases.
8. Testing requirements.
9. Validation commands.

Keep the implementation focused on the active issue.

Do not implement the solution. Guide me through the development process one step at a time.

If the GitHub issue is unavailable, ask me to provide its description.
```

## 2. Continue an Existing Issue

Use this prompt when returning to an unfinished development task.

```text
Review the current Git branch, working tree, recent commits, and relevant source files.

Identify the active GitHub issue and compare the existing implementation against its acceptance criteria.

Summarize:

1. What has been completed.
2. What remains incomplete.
3. Potential issues or blockers.
4. The next recommended development step.

Do not modify any files.

Continue guiding me from the current implementation state.
```

## 3. Learn a Go Concept

Use this prompt when encountering unfamiliar Go functionality.

```text
Explain <Go concept> in the context of Hypelo.

Include:

1. What the concept is.
2. How it works.
3. When it should be used.
4. Why it is relevant to the current implementation.
5. A small, independent example.
6. Common mistakes.
7. Relevant alternatives.

Follow idiomatic Go practices.

Do not implement the current feature for me.
```

## 4. Implementation Guidance

Use this prompt before implementing an individual feature.

```text
Help me implement <feature> for the active GitHub issue.

Explain the expected behavior and recommend the smallest maintainable solution.

Provide:

1. Relevant files and package responsibilities.
2. Recommended function or type signatures where appropriate.
3. Implementation steps.
4. Relevant Go standard library packages.
5. Expected inputs and outputs.
6. Potential edge cases.
7. Error handling considerations.
8. Testing requirements.

Do not provide the complete implementation.

Allow me to implement each step independently before continuing.
```

## 5. Review an Implementation

Use this prompt after completing a code change.

```text
Review my current implementation against the active GitHub issue and Hypelo's architecture.

Evaluate:

1. Functional correctness.
2. Idiomatic Go practices.
3. Package responsibilities.
4. Error handling.
5. Edge cases.
6. Security.
7. Cross-platform compatibility.
8. Performance.
9. Maintainability.
10. Test coverage.
11. Unnecessary complexity.

Prioritize findings by severity.

For each finding, explain:

- The affected file and location.
- The problem.
- Why it matters.
- The recommended correction.

Distinguish required fixes from optional improvements.

Do not modify the implementation unless explicitly requested.
```

## 6. Debug an Issue

Use this prompt when encountering unexpected application behavior.

```text
Help me investigate the following issue:

<describe the observed behavior or error>

Review the relevant implementation and available error output.

Provide:

1. A summary of the problem.
2. Potential root causes.
3. A recommended investigation sequence.
4. Relevant debugging commands.
5. Expected observations.
6. Potential solutions and their tradeoffs.

Prioritize identifying the root cause before recommending changes.

Do not modify source files or introduce unrelated refactoring.
```

## 7. Plan Unit Tests

Use this prompt before implementing unit tests.

```text
Review the implementation of <function, type, or package>.

Recommend unit test cases using Go's standard testing package.

Include:

1. Expected successful behavior.
2. Invalid inputs.
3. Boundary conditions.
4. Empty inputs where applicable.
5. Error conditions.
6. Relevant edge cases.
7. Expected results.

Recommend table-driven tests when appropriate.

Explain how to structure the tests without implementing them completely.

Avoid unnecessary mocking frameworks and external dependencies.
```

## 8. Review Tests

Use this prompt after implementing tests.

```text
Review the existing tests for <function or package>.

Evaluate:

1. Correctness of assertions.
2. Coverage of expected behavior.
3. Coverage of invalid input.
4. Coverage of edge cases.
5. Error handling.
6. Test readability.
7. Determinism.
8. Cross-platform compatibility.
9. Resource cleanup.

Identify missing test cases and unnecessary tests.

Recommend improvements without modifying the files.
```

## 9. Plan Integration Tests

Use this prompt when functionality spans multiple packages or system components.

```text
Review the active feature and identify appropriate integration test scenarios.

Consider interactions involving:

- CLI commands.
- Filesystem operations.
- Generated applications.
- HTTP servers.
- Child processes.
- File watching.
- Browser reload notifications.

Recommend:

1. Test scenarios.
2. Required setup.
3. Expected behavior.
4. Failure scenarios.
5. Resource cleanup.
6. Cross-platform considerations.

Prefer native Go testing tools.

Avoid machine-specific configuration and unnecessary external services.

Do not implement the tests unless explicitly requested.
```

## 10. Evaluate Architecture

Use this prompt before introducing significant architectural changes.

```text
Evaluate the following architectural proposal:

<describe the proposed change>

Review docs/architecture.md and the relevant implementation.

Analyze:

1. The problem being solved.
2. Proposed package responsibilities.
3. Dependency direction.
4. Maintainability.
5. Testability.
6. Performance implications.
7. Cross-platform compatibility.
8. Security considerations.
9. Simpler alternatives.
10. Risks of premature abstraction.

Recommend the smallest architecture that satisfies the current requirements.

Do not implement architectural changes without explicit authorization.
```

## 11. Evaluate an External Dependency

Use this prompt before introducing a third-party Go package.

```text
Evaluate whether Hypelo should introduce the following dependency:

<dependency name>

Consider:

1. The requirement being addressed.
2. Standard library alternatives.
3. Available third-party alternatives.
4. Maintenance status.
5. Licensing.
6. Security considerations.
7. Cross-platform compatibility.
8. Transitive dependencies.
9. Performance overhead.
10. Long-term maintenance cost.

Recommend whether the dependency is justified.

Verify current dependency information where possible and identify information that could not be verified.

Do not install the dependency or modify go.mod.
```

## 12. Review Performance

Use this prompt when investigating performance concerns.

```text
Review <functionality or package> for potential performance issues.

Consider:

1. Execution time.
2. Memory allocations.
3. Filesystem operations.
4. Compilation overhead.
5. Process management.
6. Concurrency overhead.
7. Redundant operations.
8. Resource cleanup.

Recommend relevant benchmarks or profiling techniques.

Distinguish measured performance problems from potential optimization opportunities.

Prioritize correctness and maintainability.

Do not perform speculative optimization or modify source files.
```

## 13. Validate an Implementation

Use this prompt before committing a completed change.

```text
Validate the current implementation against the active GitHub issue and its acceptance criteria.

Inspect the working tree and relevant changes.

Run applicable validation commands when authorized.

For Go implementation changes, consider:

- gofmt
- go vet ./...
- go test ./...
- go test -cover ./...
- go test -race ./...
- go build ./...

For repository changes, consider:

- git status --short
- git diff --check
- git diff --cached --check

Report:

1. Acceptance criteria satisfied.
2. Acceptance criteria not satisfied.
3. Validation results.
4. Failed checks.
5. Remaining risks.
6. Recommended corrections.

Do not claim that validation passed unless the results were observed.

Do not commit or push changes.
```

## 14. Generate a Commit Message

Use this prompt when a meaningful change is ready to commit.

```text
Review the current staged changes and active GitHub issue.

Recommend a Conventional Commit message that accurately describes the change.

Use the format:

<type>(<optional-scope>): <description>

Ensure that the commit message is concise, descriptive, and focused on the staged changes.

If unrelated changes are staged together, recommend separating them into individual commits.

Provide the appropriate Git command.

Do not execute the commit or push changes.
```

## 15. Prepare a Pull Request

Use this prompt when all acceptance criteria for an issue have been satisfied.

```text
Review the current branch against the target branch and active GitHub issue.

Inspect the complete branch diff and commit history.

Verify:

1. Issue acceptance criteria.
2. Implementation scope.
3. Test results.
4. Build results.
5. Documentation updates.
6. Potential regressions.
7. Unrelated changes.

Prepare a professional pull request title and description containing:

- Overview
- Changes
- Testing and validation
- Known limitations, if applicable
- Related issue

Include Closes #<issue-number> when appropriate.

Identify any remaining blockers before recommending the pull request.

Do not create, approve, or merge the pull request.
```

## 16. Create a GitHub Issue

Use this prompt when planning new functionality or repository improvements.

```text
Draft a GitHub issue for the following requirement:

<describe the requirement>

Review Hypelo's architecture, roadmap, and relevant milestone.

Provide:

1. Issue title.
2. Overview.
3. Problem statement.
4. Objectives.
5. Implementation scope.
6. Tasks.
7. Acceptance criteria.
8. Testing requirements.
9. Validation steps.
10. Out-of-scope functionality.
11. Recommended labels.
12. Recommended milestone.
13. Recommended branch name.

Keep the issue focused and achievable.

Do not duplicate existing issues.

Do not create individual task files or implement the feature.
```

## 17. Review Documentation

Use this prompt after creating or updating project documentation.

```text
Review the modified documentation for Hypelo.

Evaluate:

1. Technical accuracy.
2. Consistency with the project architecture.
3. Consistency with the development roadmap.
4. Markdown formatting.
5. Relative documentation links.
6. Clarity and readability.
7. Terminology consistency.
8. Unsupported claims.
9. Distinction between implemented and planned functionality.

Identify required corrections and optional improvements.

Do not introduce undocumented features or inaccurate usage examples.

Do not modify files unless explicitly requested.
```

## 18. Prepare a Release

Use this prompt when a GitHub milestone is approaching completion.

```text
Review the GitHub milestone for version <version>.

Compare completed issues and implemented functionality against the milestone objectives.

Verify:

1. Milestone completion.
2. Open release-blocking issues.
3. Acceptance criteria.
4. Automated test results.
5. Build results.
6. Cross-platform validation.
7. Documentation accuracy.
8. Version consistency.
9. Known limitations.

Prepare:

- A release readiness assessment.
- A release checklist.
- A proposed release title.
- Professional release notes.
- Recommended version tag.

Clearly distinguish verified results from unverified assumptions.

Do not create tags or publish releases without explicit authorization.
```

## 19. Explicit Implementation Request

Use this prompt only when delegating implementation to Copilot.

```text
I explicitly authorize you to implement the following task:

<describe the implementation task>

Review the active GitHub issue, acceptance criteria, repository architecture, and existing implementation.

Implement the smallest correct and maintainable solution.

Requirements:

- Follow idiomatic Go practices.
- Remain within the active issue scope.
- Prefer the Go standard library.
- Avoid unnecessary dependencies.
- Preserve cross-platform compatibility.
- Include appropriate automated tests.
- Update affected documentation.
- Run relevant validation commands.

After implementation, summarize:

1. Files changed.
2. Implementation decisions.
3. Tests added or updated.
4. Validation results.
5. Known limitations.
6. Remaining work.

Do not commit, push, or merge changes unless separately authorized.
```

## Recommended Development Workflow

For most GitHub issues, use the following sequence:

| Step | Prompt |
| --- | --- |
| 1 | Start a GitHub Issue |
| 2 | Learn a Go Concept, when necessary |
| 3 | Implementation Guidance |
| 4 | Review an Implementation |
| 5 | Plan Unit Tests |
| 6 | Review Tests |
| 7 | Validate an Implementation |
| 8 | Generate a Commit Message |
| 9 | Prepare a Pull Request |

Repeat implementation, review, testing, and validation steps as needed throughout the issue.

## Guiding Principle

GitHub Copilot should improve developer productivity without replacing the developer's understanding of the implementation.

Use Copilot to learn, investigate, evaluate architectural decisions, identify defects, and improve software quality.

Keep development focused, incremental, and maintainable.

---

Build with Go. Keep it simple.