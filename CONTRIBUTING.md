# Contributing to maestro-runner

Thank you for your interest in contributing! This document provides guidelines for contributing to the project.

## Code of Conduct

Please read and follow our [Code of Conduct](CODE_OF_CONDUCT.md).

## Which repository

This repository (`origin`, `pr4bh4sh/maestro-runner`) is a feature fork of [devicelab-dev/maestro-runner](https://github.com/devicelab-dev/maestro-runner) (`upstream`). It merges upstream's `main` regularly and carries extra work on top, such as the REST API server and the Python and TypeScript clients. Open pull requests here against this repository's `main`. The Go module path stays `github.com/devicelab-dev/maestro-runner`, and links in the docs to devicelab-dev point at upstream.

## Getting Started

See [README.md](README.md) for installation and setup instructions.

**Prerequisites:** Go 1.26 or newer (see `go.mod`). `make dev-setup` installs the lint tools `make check` uses.

```bash
# Run tests
make test

# Run all checks (lint, vet, test)
make check
```

### Git hooks

`make hooks-install` points `core.hooksPath` at `.githooks/`, enabling:

- `commit-msg`: enforces Conventional Commit titles (see below).
- `pre-push`: runs unit tests for what the push changes. Go changes run Go tests (minus `pkg/driver/browser/cdp`) plus the Python and TypeScript client unit tests; client-only changes run that client's tests; other changes run nothing. It fails if a needed `client/python/.venv` or `client/typescript/node_modules` is missing; the error prints the install command.

### Makefile targets

| Target | What it does |
|---|---|
| `make build` | Build `./maestro-runner` and copy it to `~/.maestro-runner/bin` |
| `make test` / `make test-race` | Go tests (with `-race`) |
| `make check` | gofmt, vet, staticcheck, revive, gosec, … and race tests |
| `make ci` | Same as `check`, with the 80% coverage gate |
| `make validate FLOW=<path>` | `maestro-runner lint` the given flow file or directory |
| `make client-test` | Python and TypeScript client unit tests |
| `make lint-py` | ruff and mypy on the Python client |
| `make hooks-install` | Enable the git hooks above |

### CI

- `.github/workflows/ci.yml`: gofmt and golangci-lint, then Go tests split into static shards (`cdp`, `s1`–`s3`; every package must be in exactly one shard), plus Python client tests and lint.
- `.github/workflows/e2e-android.yml`: Android emulator E2E, a matrix over the `uiautomator2`, `devicelab` and `appium` drivers, running the YAML flows in `e2e/workspaces/` and the Python and TypeScript device tests.
- The animation test APK (`drivers/android/animation-test-app-debug.apk`) is built from `e2e/android-animation-app/` (`./gradlew :app:assembleDebug`).

### Running E2E flows locally

With an emulator booted (the `android-emulator` skill starts the one CI uses):

```bash
make build
./maestro-runner --platform android test e2e/workspaces/contacts/add_contact_android.yaml
adb install -r -g drivers/android/animation-test-app-debug.apk   # for e2e/workspaces/animation
```

Add `--driver devicelab` or `--driver appium` to match a CI matrix leg.

### Claude Code skills

`.claude/skills/` holds project skills for AI agents:

- `android-emulator`: start the emulator the Android E2E suite expects.
- `device-integration-testing`: device lock, server auto-start and teardown pitfalls in device tests.
- `git-commit`: Conventional Commit messages.
- `go-test-runner`: Go tests, race, coverage and quality checks.
- `merge-upstream`: merge upstream `devicelab-dev/maestro-runner` main.
- `pr-origin-only`: open PRs against `origin` only, never upstream.
- `python-test-runner`: pytest, ruff and mypy for `client/python/`.
- `typescript-test-runner`: Jest, lint and build for `client/typescript/`.

Tests that need an Android device are skipped unless `MAESTRO_TEST_DEVICE` names it:

```bash
MAESTRO_TEST_DEVICE=emulator-5554 go test ./pkg/device
```

Use an emulator that nothing else is using. The tests uninstall and reinstall UIAutomator2, remove Appium Settings, and remove all of adb's port forwards, including those of other devices.

## How to Contribute

### Reporting Bugs

1. Check existing [issues](https://github.com/devicelab-dev/maestro-runner/issues) to avoid duplicates
2. Use the bug report template (`.github/ISSUE_TEMPLATE/bug_report.md`)
3. Include:
   - Go version (`go version`)
   - OS and version
   - Steps to reproduce
   - Expected vs actual behavior
   - Relevant flow files (anonymized)

### Suggesting Features

1. Check existing issues and discussions
2. Use the feature request template
3. Explain the use case and expected behavior

### Pull Requests

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Make your changes
4. Run checks: `make check`
5. Commit with clear messages
6. Push and create a Pull Request

## Development Guidelines

### Code Style

- Follow standard Go conventions
- Run `make check` before committing
- Keep functions small and focused
- Add comments for exported types and functions

### Commit Messages

This repository enforces Conventional Commit style commit titles through a `commit-msg` hook.

Install hooks once after cloning:

```bash
make hooks-install
```

Required first-line format:

```text
<type>(<scope>)!: <subject>
<type>: <subject>
```

Allowed types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`

Examples:

```text
feat(ios): add retry for session creation
fix: handle empty response body
chore!: remove deprecated flag
```

Use clear and descriptive messages:

```
Add support for swipe gestures

- Implement SwipeStep parsing
- Add swipe command to Appium driver
- Add tests for swipe directions
```

### Testing

- Write tests for new functionality
- Maintain or improve code coverage

### Documentation

- Update relevant documentation for changes
- Add godoc comments for exported APIs
- Update CHANGELOG.md for notable changes

## Project Structure

See [DEVELOPER.md](DEVELOPER.md) for architecture details and extension guides.

## Review Process

1. All PRs require at least one review
2. CI must pass (lint, test, build)
3. New features need tests
4. Breaking changes need discussion first

## Getting Help

- Open an issue for questions
- Tag maintainers if blocked

## License

By contributing, you agree that your contributions will be licensed under the Apache License 2.0.
