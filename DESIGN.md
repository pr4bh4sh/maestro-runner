# Design

## Overview

maestro-runner is a test runner that executes [Maestro](https://maestro.mobile.dev/) YAML flow files on multiple backends. It keeps the Maestro YAML format but replaces the execution engine with a pluggable, configurable architecture.

## Architecture

```
┌──────────────┐       ┌──────────────┐       ┌──────────────┐
│     YAML     │──────▶│    Driver    │──────▶│    Report    │
│   (parser)   │       │  (contract)  │       │  (generator) │
└──────────────┘       └──────┬───────┘       └──────────────┘
                              │
      ┌──────────────┬────────┼────────┬──────────────┐
      │              │        │        │              │
  DeviceLab    UIAutomator2  WDA    Appium      CDP (browser)

All drivers implement the same interface.
```

Drivers (`--driver`): `devicelab` (default on Android and iOS), `devicelab-legacy` (previous iOS runner), `uiautomator2`, `wda`, `appium`, and `cdp` for `--platform web`. An [apksim](docs/apksim.md) device (experimental) runs DeviceLab inside the app, or `uiautomator2` from outside.

### Three independent parts

**1. Step Parser** (`pkg/flow`) — Parses Maestro steps from YAML flow files or JSON (for the REST API). Changes here don't affect drivers.

**2. Driver** (`pkg/core`, `pkg/driver`) — Interface that all backends implement. Adding a new driver means implementing the interface — nothing else changes.

**3. Report** (`pkg/report`) — Consumes execution results and generates reports (JSON, HTML, JUnit XML, Allure). Changes here don't affect drivers.

### REST API Server

The `server` package (`pkg/server`) provides an alternative entry point. Instead of parsing YAML files, it accepts JSON steps over HTTP and delegates them to a Driver session. This enables programmatic automation from any language.

```
┌──────────────┐       ┌──────────────┐       ┌──────────────┐
│  YAML files  │──────▶│              │       │              │
│   (parser)   │       │    Driver    │──────▶│    Report    │
│              │       │  (contract)  │       │  (generator) │
│  JSON / HTTP │──────▶│              │       │              │
│   (server)   │       └──────┬───────┘       └──────────────┘
└──────────────┘              │
      ┌──────────────┬────────┼────────┬──────────────┐
      │              │        │        │              │
  DeviceLab    UIAutomator2  WDA    Appium      CDP (browser)
```

### Impact matrix

| Change | Parser | Driver | Report |
|--------|--------|--------|--------|
| Add new driver (e.g., Detox) | No change | New implementation | No change |
| Change YAML syntax | Change | No change | No change |
| Add report format | No change | No change | Change |
| New command (e.g., `doubleTap`) | Parse it | All implement | No change |

## Why not just use Maestro?

Maestro is a great YAML format for mobile UI tests, but the runner has architectural issues that limit real-world usage.

### Hardcoded ports

```kotlin
// AndroidDriver.kt
private const val DefaultDriverHostPort = 7001  // No parallel execution
```

Android uses gRPC on port 7001, iOS uses HTTP on port 22087. Both hardcoded. You can't run parallel tests on the same machine.

### Hardcoded timeouts

```kotlin
// Orchestra.kt
class Orchestra(
    private val lookupTimeoutMs: Long = 17000L,
    private val optionalLookupTimeoutMs: Long = 7000L,
)
```

No way to configure these per-flow or per-command. Feature requests for configurable timeouts have been open since 2022 (#423, #684, #1252).

### Flaky text input

Character-by-character input via `pressKeyCode()`. No Unicode support. Drops and mangles characters under load.

### Monolithic orchestrator

`Orchestra.kt` is 1500+ lines with a single method handling 50+ command types via a massive `when` block. `MaestroCommand.kt` uses 35+ nullable fields instead of a type hierarchy.

### Our approach

| Maestro limitation | maestro-runner |
|---|---|
| Hardcoded ports | Dynamic ports, parallel-ready |
| Hardcoded timeouts | Configurable per-flow and per-command |
| Character-by-character input | On-device DeviceLab agent / Appium Unicode IME / direct UIAutomator2 |
| No cloud support | BrowserStack, Sauce Labs, LambdaTest, TestingBot via Appium |
| 1500-line god class | Small, focused components |
| Tight coupling | Parser, Driver, Report are independent |

## Design principles

1. **Driver-agnostic** — DeviceLab, UIAutomator2, WDA, Appium and CDP are equal implementations of the same interface
2. **Configurable** — Timeouts, idle waits, and driver settings at every level
3. **Small components** — Aim for small, focused files and no god classes (an aspiration: some files, such as `pkg/cli/test.go` and `pkg/driver/devicelab/commands.go`, are still large)
4. **Independent parts** — Changes in one part don't cascade
5. **Cloud-native** — First-class support for remote device providers
