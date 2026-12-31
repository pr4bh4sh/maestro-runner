# Developer Guide

How the code is organized and how to extend it.

## Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│    YAML     │────▶│   Executor  │────▶│   Report    │
│   Parser    │     │   (Driver)  │     │  Generator  │
└─────────────┘     └─────────────┘     └─────────────┘
     flow/         core/ + driver/         report/
```

1. **YAML Parser** (`pkg/flow`) — Parses Maestro flow files into typed step structures
2. **Executor** (`pkg/executor`) — Orchestrates flow execution, delegates commands to Driver implementations
3. **Report** (`pkg/report`) — Generates test reports (JSON, HTML, JUnit XML, Allure)

## Packages

| Package | Purpose |
|---------|---------|
| `pkg/cli` | CLI commands and argument parsing; driver selection (`CreateDriver` → `CreateAndroidDriver` / `CreateIOSDriver` / `CreateWebDriver`) |
| `pkg/config` | Configuration file loading (`config.yaml`) |
| `pkg/core` | Core types: Driver interface and optional extension interfaces, CommandResult, StepStatus, Artifacts |
| `pkg/device` | Android device management via ADB |
| `pkg/emulator` | Android emulator start/stop (`--start-emulator`, `--auto-start-emulator`) |
| `pkg/simulator` | iOS simulator start/stop, recording and prompts |
| `pkg/iosinstall` | App install/uninstall on a physical iOS device |
| `pkg/apksim` | apksim control-socket client, view dump to UIAutomator XML, retargeting of the in-app DeviceLab agent |
| `pkg/maestro` | WebSocket client for the DeviceLab on-device Android agent |
| `pkg/driver/devicelab` | DeviceLab driver (Android, default) |
| `pkg/driver/devicelab_ios` | DeviceLab driver (iOS, default): host side of the prebuilt iOS agent |
| `pkg/driver/devicelab_ios_legacy` | Previous DeviceLab iOS runner (`--driver devicelab-legacy`) |
| `pkg/driver/apksim` | apksim driver (Android, experimental): the UIAutomator2 driver over the control socket |
| `pkg/driver/appium` | Appium driver (Android/iOS, local and cloud) |
| `pkg/driver/uiautomator2` | UIAutomator2 driver (Android, direct) |
| `pkg/driver/wda` | WebDriverAgent driver (iOS) |
| `pkg/driver/browser/cdp` | Browser driver (`--platform web`) over Chrome DevTools Protocol |
| `pkg/driver/mock` | Mock driver for testing |
| `pkg/flutter` | Flutter VM Service fallback for element finding |
| `pkg/cloud` | Cloud device providers (BrowserStack, Sauce Labs, …) and Appium session export |
| `pkg/executor` | Flow runner — orchestrates step execution and callbacks |
| `pkg/flow` | Step types, Selectors, YAML and JSON parsing |
| `pkg/jsengine` | JavaScript evaluation engine (evalScript, assertTrue) |
| `pkg/server` | REST API server — session-based HTTP bridge to core.Driver |
| `pkg/report` | JSON, HTML, JUnit XML and Allure report generation |
| `pkg/uiautomator2` | UIAutomator2 HTTP protocol client |
| `pkg/validator` | Pre-execution flow validation and tag filtering |
| `pkg/logger` | File logger used across packages |
| `pkg/telemetry` | One anonymous usage event per run |

## Key Interfaces

### Driver (`pkg/core/driver.go`)

The abstraction all backends implement:

```go
type Driver interface {
    Execute(step flow.Step) *CommandResult
    Screenshot() ([]byte, error)
    Hierarchy() ([]byte, error)
    GetState() *StateSnapshot
    GetPlatformInfo() *PlatformInfo
    SetFindTimeout(ms int)
    SetWaitForIdleTimeout(ms int) error
    SetContext(ctx context.Context)
}
```

A driver can also implement optional interfaces from the same file, which the executor checks with a type assertion: `CDPStateProvider`, `AppLifecycleManager`, `WebViewDetector`, `TypingFrequencyConfigurer`, `SessionEnsurer`, `ScreenRecorder` (`--record`) and `FlowAware`. Wrappers such as the Flutter driver expose the driver inside through `Inner()`; call `core.Unwrap(d)` before such an assertion.

### Step (`pkg/flow/step.go`)

All flow steps implement:

```go
type Step interface {
    Type() StepType
    IsOptional() bool
    Label() string
    Describe() string
    // PlatformGate returns the platform this step is restricted to
    // ("ios"/"android"/"web", lowercased) or "" to run on all platforms.
    PlatformGate() string
}
```

`BaseStep` implements all five methods (`PlatformGate()` reads the step's `platform:` key), so a new step type embeds `BaseStep` and usually overrides only `Describe()`.

## How to Add a New Driver

### 1. Create the driver package

```
pkg/driver/mydriver/
├── driver.go       # Driver implementation
├── driver_test.go  # Tests
└── commands.go     # Command implementations
```

### 2. Implement the Driver interface

```go
package mydriver

import (
    "context"
    "fmt"

    "github.com/devicelab-dev/maestro-runner/pkg/core"
    "github.com/devicelab-dev/maestro-runner/pkg/flow"
)

type Driver struct {
    findTimeout int
    ctx         context.Context
}

func (d *Driver) Execute(step flow.Step) *core.CommandResult {
    switch s := step.(type) {
    case *flow.TapOnStep:
        return d.executeTap(s)
    case *flow.InputTextStep:
        return d.executeInputText(s)
    default:
        return &core.CommandResult{
            Success: false,
            Error:   fmt.Errorf("unsupported step: %s", step.Type()),
        }
    }
}

func (d *Driver) Screenshot() ([]byte, error)       { /* capture screenshot */ }
func (d *Driver) Hierarchy() ([]byte, error)         { /* capture UI hierarchy */ }
func (d *Driver) GetState() *core.StateSnapshot      { /* return current state */ }
func (d *Driver) GetPlatformInfo() *core.PlatformInfo { /* return platform info */ }
func (d *Driver) SetFindTimeout(ms int)              { d.findTimeout = ms }
func (d *Driver) SetWaitForIdleTimeout(ms int) error  { return nil }
func (d *Driver) SetContext(ctx context.Context)     { d.ctx = ctx } // parent context for find/poll loops
```

### 3. Register the driver

`cli.CreateDriver` (`pkg/cli/test.go`) dispatches on the platform to `CreateAndroidDriver` (`pkg/cli/android.go`), `CreateIOSDriver` (`pkg/cli/ios.go`) or `CreateWebDriver` (`pkg/cli/web.go`), and each of those switches on the `--driver` value. Add a case there, and add the name to the `--driver` flag's usage text in `pkg/cli/cli.go`. The `test` command routes `--driver appium` before `CreateDriver` (`executeFlowsWithMode` in `pkg/cli/test.go`); of the platform factories only `CreateAndroidDriver` also accepts `appium`.

## How to Add a New Step Type

### 1. Add the step type constant in `pkg/flow/step.go`

```go
const (
    StepMyNewCommand StepType = "myNewCommand"
)
```

### 2. Create the step struct

```go
type MyNewCommandStep struct {
    BaseStep `yaml:",inline" json:",inline"`
    Target   string `yaml:"target" json:"target,omitempty"`
}

func (s *MyNewCommandStep) Describe() string {
    return fmt.Sprintf("myNewCommand on %s", s.Target)
}
```

### 3. Add parsing in `pkg/flow/parser.go`

Add the new command key to `decodeStep()` (called from `parseStep()`).

### 3b. Add JSON parsing in `pkg/flow/json.go` (REST API)

Give every field a `json:` tag and add a `case StepMyNewCommand:` to `unmarshalStepByType()` (behind `UnmarshalStep`). Without it the step parses from YAML but the REST server (`pkg/server`) answers it with 400 "unsupported step type". Skip this only for steps that must run in YAML flows only.

### 4. Add driver handling

In each driver's `Execute()` method, add a `case *flow.MyNewCommandStep` branch.

### 5. Add tests

- Parser test in `pkg/flow/parser_test.go`
- JSON test in `pkg/flow/json_test.go` (if you added a `json.go` case)
- Driver test in `pkg/driver/<driver>/driver_test.go`

## Result Model

```
SuiteResult
├── Flows []FlowResult
│   ├── PlatformInfo
│   ├── OnFlowStart []StepResult
│   ├── Steps []StepResult
│   │   ├── Status (passed/failed/skipped/warned/errored)
│   │   ├── Duration
│   │   ├── Error
│   │   ├── Attachments (screenshots, hierarchy)
│   │   └── SubFlowResult (for runFlow steps)
│   └── OnFlowComplete []StepResult
└── Summary (passed/failed/skipped counts)
```

## Status Values

There are two status types. `core.StepStatus` (`pkg/core/status.go`) is what the executor records for a step:

| Status | Meaning |
|--------|---------|
| `pending` | Not yet executed |
| `running` | Currently executing |
| `passed` | Completed successfully |
| `failed` | Assertion/expectation failed |
| `errored` | Unexpected error (infrastructure, timeout, crash) |
| `skipped` | Skipped (condition not met or previous step failed) |
| `warned` | Optional step failed (non-blocking) |

`report.Status` (`pkg/report/types.go`) is what the written reports carry, and has only `pending`, `running`, `passed`, `failed` and `skipped`. `errored` and `warned` exist only in `core.StepStatus`; don't expect them in `report.json`.

## Speed Gate

`tools/speedgate` fails when a command type got slower. It reads the reports of
repeated runs of one suite (same device, same driver), takes the median duration
of each command type over every passed step (container steps such as `repeat`
count their children, not themselves), and compares it with
`benchmarks/speed-baseline.json`. A type regresses when its median is slower by
more than **both** `--threshold-pct` (default 20) and `--threshold-ms` (default
50). Types with fewer than `--min-samples` (default 3) passed steps are not
judged. Exit status: 0 no regression, 1 regression, 2 bad input or no baseline.

The baseline is written by hand from real runs, since it needs a device:

```bash
make build
for i in 1 2 3; do
  maestro-runner --device <SERIAL> test --output /tmp/sg/$i \
    /Users/omnarayan/work/temp/TestHive/maestro-tests/auth-suite.yaml
done
make speedgate REPORTS="/tmp/sg/1 /tmp/sg/2 /tmp/sg/3" WRITE=1   # write the baseline
make speedgate REPORTS="/tmp/sg/1 /tmp/sg/2 /tmp/sg/3"           # compare against it
```

A baseline holds for the device, driver and suite it came from; the tool refuses
to pool reports of different drivers or platforms, and warns when the baseline's
differ from the reports'. Say which device and suite in the commit that adds or
updates the baseline. Run it directly for other paths or thresholds:
`go run ./tools/speedgate --baseline <file> --threshold-pct 30 <report-dir>...`.

## Hierarchy Parity (DeviceLab Android)

`tools/hierparity` checks that the DeviceLab Android agent reads every labelled
element Android's own `uiautomator dump` reads, in the same place. With the
screen to check in front and left alone:

```bash
make build
make hierparity DEVICE=<SERIAL>        # or: go run ./tools/hierparity --device <SERIAL> --save /tmp/hp
```

It reads the screen with `maestro-runner hierarchy`, stops the agent (only one
process can hold UiAutomation), then runs `uiautomator dump`. Every element of
the dump with a text or content-desc must be in the agent's read with the same
label and bounds overlapping by IoU 0.5 or more (recall, at least 0.9), and the
agent's elements inside the dump's window must be in the dump (precision, at
least 0.8). The dump reads the active window only, so the agent's SystemUI
elements and those outside that window are not counted. Exit status: 0 pass,
1 below a threshold, 2 bad input. A screen that changes between the two reads
counts as a loss, so use still screens. `--agent agent.json --dump dump.xml`
compares two saved reads.

Run it over a few screens of each app suite before bundling a new agent. It
found the agent missing a whole app behind a starting window Android never
removed (agent 5ab75d5).
