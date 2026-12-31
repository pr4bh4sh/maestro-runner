# maestro-runner CLI reference

Every command, flag, environment variable, `config.yaml` key, flow-header field and step type that maestro-runner accepts. The flag tables are generated from the urfave/cli definitions in `pkg/cli/` (`GlobalFlags` in `cli.go`, the command definitions in `test.go`, `server.go`, `device.go`, …); the defaults are the flag defaults in code. `maestro-runner <command> --help` prints the same information for your build.

## Usage

```
maestro-runner [global options] <command> [command options] [arguments]
maestro-runner [global options] [test options] <flow-file-or-folder>...
```

- With no command, maestro-runner runs flows: `maestro-runner flows/` is the same as `maestro-runner test flows/`, and the root accepts both the global and the `test` flags.
- Options may follow the flow paths, as Maestro accepts (`maestro-runner test flow.yaml --format junit`), and global options given after `test` are moved ahead of it. Everything after a bare `--` is left as it is.

## Commands

| Command | Arguments | Description |
|---|---|---|
| `test` | `<flow-file-or-folder>...` | Run Maestro flows on a device ([flags](#test-flags)) |
| `server` | | Start the REST API server for remote test execution ([flags](#server-flags), [REST API](rest-api-server.md)) |
| `hierarchy` | | Print the view hierarchy of the connected device ([flags](#hierarchy-flags)) |
| `screenshot` | `[output.png]` | Capture a screenshot of the connected device to `screenshot.png`, or the given path; `-` writes the PNG to stdout |
| `lint` | `<flow.yaml \| directory> [...]` | Check flow files for syntax errors without running them ([flags](#lint-flags)) |
| `devices` | | List the devices, emulators and simulators this machine can see ([flags](#devices-flags)) |
| `doctor` | | Check this machine for everything a run needs ([flags](#doctor-flags)) |
| `wda version` | | Show current WebDriverAgent version |
| `wda update` | `[version]` | Update WebDriverAgent to latest or specific version ([flags](#wda-update-flags)) |
| `skills install` | | Write SKILL.md, telling an agent how to write and run maestro-runner flows ([flags](#skills-install-flags)) |

The device commands (`hierarchy`, `screenshot`) take the device, platform and driver from the [global flags](#global-flags), e.g. `maestro-runner --device emulator-5554 hierarchy`.

### Unregistered: `start-device`

`pkg/cli/device.go` defines a `start-device` command (`--os-version`, `--device-locale`, `--force-create`) but it is **not registered** in `cli.go`, so it cannot be run; its action is a stub that prints "Not yet implemented". To start a device use `--start-emulator`, `--start-simulator` or `--auto-start-emulator` instead.

## Global flags

Available to every command. Boolean flags take no value (`--verbose`); set them false with `--flag=false`.

| Flag | Aliases | Env vars | Default | Description |
|---|---|---|---|---|
| `--platform` | `-p` | `MAESTRO_PLATFORM` |  | Platform to run on (ios, android, web) |
| `--device` | `--udid` | `MAESTRO_DEVICE` |  | Device ID to run on (can be comma-separated) |
| `--driver` | `-d` | `MAESTRO_DRIVER` |  | Driver to use. Android: devicelab (default) or uiautomator2 or appium, on apksim devicelab runs inside the app and uiautomator2 from outside (experimental); iOS: devicelab (default) or wda or appium (devicelab-legacy: the previous devicelab runner, kept for comparison); web: cdp. Leave unset to take each platform's default. |
| `--appium-url` |  | `APPIUM_URL` | `"http://127.0.0.1:4723"` | Appium server URL (for appium driver) |
| `--appium-session-file` |  | `MAESTRO_APPIUM_SESSION_FILE` |  | Write live Appium session info (sessionId, appiumUrl per device) to this JSON file for external tools to attach. Empty = disabled. |
| `--caps` |  | `APPIUM_CAPS` |  | Path to Appium capabilities JSON file |
| `--verbose` |  | `MAESTRO_VERBOSE` | `false` | Enable verbose logging |
| `--app-file` |  | `MAESTRO_APP_FILE` |  | App binary (.apk, .app, .ipa) to install before testing. May be a local path or an http(s) URL; a URL is downloaded and cached under ~/.maestro-runner/app-cache, and a .zip is unpacked to the .app/.ipa inside. |
| `--app-file-sha256` |  | `MAESTRO_APP_FILE_SHA256` |  | Expected SHA-256 (hex) of a downloaded --app-file; the download is rejected if it does not match. Also makes the cache content-addressed, so a changed artifact is refetched. |
| `--no-ansi` |  |  | `false` | Disable ANSI colors |
| `--no-app-install` |  | `MAESTRO_NO_APP_INSTALL` | `false` | Skip app installation even if --app-file is provided |
| `--no-driver-install` |  | `MAESTRO_NO_DRIVER_INSTALL` | `false` | Skip driver installation (UIAutomator2, WDA, DeviceLab) |
| `--team-id` | `--apple-team-id` | `MAESTRO_TEAM_ID`, `DEVELOPMENT_TEAM` |  | Apple Development Team ID for WDA code signing (iOS) |
| `--wda-bundle-id` |  | `MAESTRO_WDA_BUNDLE_ID` |  | Custom WDA bundle identifier for code signing (iOS) |
| `--wda-url` |  | `MAESTRO_WDA_URL` |  | URL of a WebDriverAgent that is already running for the --device, such as http://127.0.0.1:8100: drive it instead of building and starting one, and leave it running (iOS, --driver wda) |
| `--launch-env` |  |  |  | Environment variable as NAME=value for every launch the runner makes (launchApp and the start of a session, not openLink); repeatable. A launchApp's own environment wins for the same name (iOS, --driver wda) |
| `--reuse-wda` |  | `MAESTRO_REUSE_WDA` | `false` | Leave WebDriverAgent running when the run ends, and drive the one an earlier run left on the same device when it is the same build and ready, with a new session, instead of starting one (iOS, --driver wda) |
| `--start-emulator` |  | `MAESTRO_START_EMULATOR` |  | Start Android emulator with AVD name (e.g., Pixel_7_API_33) |
| `--start-simulator` |  | `MAESTRO_START_SIMULATOR` |  | Start iOS simulator by name or UDID (e.g., 'iPhone 15 Pro') |
| `--auto-start-emulator` |  | `MAESTRO_AUTO_START_EMULATOR` | `false` | Auto-start an emulator/simulator if no devices found |
| `--shutdown-after` |  | `MAESTRO_SHUTDOWN_AFTER` | `true` | Shutdown emulators/simulators started by maestro-runner after tests |
| `--boot-timeout` |  |  | `180` | Device boot timeout in seconds |
| `--driver-start-timeout` |  | `MAESTRO_DRIVER_START_TIMEOUT` | `0` | Override driver start timeout in seconds (0 = use driver default — 30s for UIAutomator2 / DeviceLab Android, 90s for WDA iOS). Bump to 120+ for slow cloud farms (AWS Device Farm, low-end shared devices) where APK install + dex2oat takes >30s. |
| `--new-command-timeout` |  | `MAESTRO_NEW_COMMAND_TIMEOUT` | `0` | Set appium:newCommandTimeout (seconds) for the Appium session when it is not already set in --caps. 0 = leave unset (honor the caps-file value, else the Appium server default). Raise this for cloud farms where --parallel pre-creates sessions that sit idle during setup and would otherwise be reaped. |
| `--host` |  |  |  | _Hidden._  |
| `--port` |  |  |  | _Hidden._  |
| `--driver-host-port` |  |  |  | _Hidden._  |

`--host`, `--port` and `--driver-host-port` are hidden: Maestro's driver connection options, accepted and ignored because maestro-runner manages its own driver. (`server` has its own, real `--host`/`--port`; see [server flags](#server-flags).)

## `test` flags

| Flag | Aliases | Env vars | Default | Description |
|---|---|---|---|---|
| `--config` |  |  |  | Path to workspace config.yaml |
| `--env` | `-e` |  |  | Environment variable for the flows: KEY=VALUE, or KEY alone to pass KEY from the shell environment. Repeat for more; a value may contain commas and '=' |
| `--env-file` |  | `MAESTRO_ENV_FILE` |  | Path to .env file (KEY=VALUE per line, # comments, single/double quoting) |
| `--include-tags` |  |  |  | Only include flows with these tags |
| `--exclude-tags` |  |  |  | Exclude flows with these tags |
| `--output` |  |  |  | Output directory for reports (default: ./reports) |
| `--flatten` |  |  | `false` | Don't create timestamp subfolder (requires --output) |
| `--retries` |  |  | `0` | Run flows that fail again, up to N more times, in the same run (the device agent stays up; the report keeps every attempt) |
| `--retry-failed` |  |  | `false` | Run only the flows that failed in the previous run (looks for the last report under the same --output directory) |
| `--pause-on-failure` |  | `MAESTRO_PAUSE_ON_FAILURE` | `false` | When a step fails its flow, pause there with the device and app left as they are: print the screen's elements, save a screenshot, run steps on it, then retry the step or continue. Interactive terminals only: ignored with a warning when stdin is not a terminal (CI) and with --parallel or several devices |
| `--parallel` |  |  | `0` | Run tests in parallel on N devices (auto-selects available devices) |
| `--continuous` | `-c` |  | `false` | Enable continuous mode for single flow |
| `--headed` |  |  | `false` | Show browser window (web only, default is headless) |
| `--browser` |  | `MAESTRO_BROWSER` |  | Browser to use: chrome, chromium, or path to binary (web only) |
| `--user-data-dir` |  | `MAESTRO_USER_DATA_DIR` |  | Chrome user-data-dir for a persistent profile across runs (web only). Cookies / localStorage / extensions are reused. |
| `--window-size` | `--screen-size` | `MAESTRO_WINDOW_SIZE` |  | Browser viewport as WxH, e.g. 390x844 (web only, default 1280x800). Lets one suite run against phone, tablet and desktop breakpoints. |
| `--wait-for-idle-timeout` |  | `MAESTRO_WAIT_FOR_IDLE_TIMEOUT` | `200` | Wait for device idle in ms (0 = disabled, default 200). On iOS WDA only 0 has an effect: it turns off the settle before each action |
| `--step-delay` |  | `MAESTRO_STEP_DELAY` | `0` | Pause between steps in ms (default 0 — no delay). For pacing demos or apps whose animations outrun assertions. Flows can override with stepDelay in their config. |
| `--condition-timeout` |  | `MAESTRO_CONDITION_TIMEOUT` | `0` | Fixed timeout in ms for when:/while: condition checks. Unset: as Maestro, 7s less the time since the last step (at least 1s). Override per condition with `timeout:`. |
| `--find-timeout` |  | `MAESTRO_FIND_TIMEOUT` | `0` | Default timeout in ms to find an element, for steps without their own timeout (unset: the driver default, 17000 on most drivers, as Maestro). Lower it, e.g. 3000, to make a wrong selector fail fast while writing flows. A flow's commandTimeout overrides it. |
| `--disable-animations` |  | `MAESTRO_DISABLE_ANIMATIONS` | `false` | Switch the device's system animations off for the run and restore them afterwards (Android). Same as Maestro's workspace `platform: android: disableAnimations: true` |
| `--insecure` |  | `MAESTRO_INSECURE` | `false` | Skip TLS certificate verification for runScript http.* calls (self-signed endpoints). Override per request with `insecure: true`. |
| `--typing-frequency` |  | `MAESTRO_TYPING_FREQUENCY` | `30` | Typing speed in keys/sec (default 30). Lower values help apps that drop fast key events. Applies to WDA and the DeviceLab iOS driver (all typing) and to keyPress-mode inputText on uiautomator2; the default DeviceLab Android driver types through its agent and is unaffected. |
| `--no-flutter-fallback` |  |  | `false` | Disable automatic Flutter VM Service fallback |
| `--apksim-spare` |  |  | `false` | apksim with the default (DeviceLab) driver: keep a second instance standing by with the app's data clean, so a launchApp or clearState that clears state switches to it at once. Faster for suites that clear state often; uses the memory of a second instance. |
| `--apksim-fast-idle` |  |  | `false` | apksim with the default (DeviceLab) driver: do not wait for animations that leave the screen's elements unchanged. Faster, but a tap can land in the middle of a screen transition; use only for apps without animated transitions. |
| `--android-tcp-forward` |  |  | `false` | Force TCP-to-TCP adb forward for Android drivers (auto-enabled when $DEVICEFARM_DEVICE_UDID is set; needed on AWS Device Farm and similar sandboxes that block localfilesystem:/localabstract: forwards) |
| `--artifacts` |  |  | `"on-failure"` | When to capture screenshots/hierarchy: on-failure (default), always, never |
| `--update-screenshots` |  | `MAESTRO_UPDATE_SCREENSHOTS` | `false` | Overwrite existing assertScreenshot baselines with the current screen (missing baselines are always seeded on first run) |
| `--record` |  |  | `false` | Record the screen during every flow and save recording.mp4 into the flow's report assets (Android devices/emulators and iOS simulators). Shorthand for --video always |
| `--video` |  | `MAESTRO_VIDEO` |  | When to keep screen recordings: never (default), always, on-failure. A recording can only be made while the flow runs, so on-failure records every flow and keeps only the ones that failed |
| `--format` |  |  |  | As Maestro: junit or html also writes that report to --output <file> (default report.xml / report.html); the full reports then go to --test-output-dir (default ./reports) |
| `--test-output-dir` |  |  |  | As Maestro: directory for the reports and artifacts (the same as --output when --format is not given) |
| `--debug-output` |  |  |  | As Maestro: directory for the logs and artifacts; used for the reports when --test-output-dir is not given |
| `--flatten-debug-output` |  |  | `false` | As Maestro: no timestamp subfolder (the same as --flatten) |
| `--shard-split` | `--shards`, `-s` |  | `0` | As Maestro: split the flows across N devices (the same as --parallel) |
| `--shard-all` |  |  | `0` | _Hidden._ Maestro's run-every-flow-on-each-device mode; not supported (use --parallel to split flows) |
| `--test-suite-name` |  |  |  | _Hidden._  |
| `--reinstall-driver` |  |  | `false` | _Hidden._  |
| `--no-reinstall-driver` |  |  | `false` | _Hidden._  |
| `--headless` |  |  | `false` | _Hidden._  |
| `--analyze` |  |  | `false` | _Hidden._  |
| `--api-key` |  |  |  | _Hidden._  |
| `--api-url` |  |  |  | _Hidden._  |

Rows marked _Hidden._ are Maestro options that are accepted for compatibility and do not appear in `--help`; except `--shard-all` (rejected as unsupported), they are ignored.

## `server` flags

| Flag | Aliases | Env vars | Default | Description |
|---|---|---|---|---|
| `--host` |  | `MAESTRO_SERVER_HOST` | `"127.0.0.1"` | Address to listen on; use 0.0.0.0 to accept connections from other machines (no authentication) |
| `--port` |  | `MAESTRO_SERVER_PORT` | `9999` | Port to listen on |
| `--wait-for-idle-timeout` |  | `MAESTRO_WAIT_FOR_IDLE_TIMEOUT` | `200` | Wait for device idle in ms (0 = disabled, default 200). On iOS WDA only 0 has an effect: it turns off the settle before each action |
| `--headed` |  |  | `false` | Show the browser window for web sessions (default is headless) |
| `--browser` |  | `MAESTRO_BROWSER` |  | Browser for web sessions: chrome, chromium, or path to binary |
| `--window-size` | `--screen-size` | `MAESTRO_WINDOW_SIZE` |  | Browser viewport for web sessions as WxH, e.g. 390x844 (default 1280x800) |
| `--user-data-dir` |  | `MAESTRO_USER_DATA_DIR` |  | Chrome user-data-dir for a persistent profile across web sessions |

`MAESTRO_SERVER_HOST`/`--host` defaults to loopback only; the server has no authentication. The global flags given to `server` (`--driver`, `--app-file`, `--appium-url`, `--caps`, `--team-id`, …) are the defaults for every session it creates; a session request's own platform, driver, app and device win. See [REST API Server](rest-api-server.md).

## Other command flags

### `hierarchy` flags

| Flag | Aliases | Env vars | Default | Description |
|---|---|---|---|---|
| `--compact` |  |  | `false` | Flat one-line-per-element output instead of a JSON tree |
| `--find` |  |  |  | Only show elements whose type/id/text contains this substring (case-insensitive) |
| `--screenshot` |  |  |  | Also capture a screenshot to this path, from the same session |
| `--format` |  |  |  | Output format: tree (normalized, the default) or maestro (Maestro's `maestro hierarchy` JSON; the default when run as `maestro`) |

### `lint` flags

| Flag | Aliases | Env vars | Default | Description |
|---|---|---|---|---|
| `--quiet` |  |  | `false` | Only print failures, not the per-file OK lines |
| `--json` |  |  | `false` | Emit JSON instead of per-file lines |

### `devices` flags

| Flag | Aliases | Env vars | Default | Description |
|---|---|---|---|---|
| `--all` |  |  | `false` | Include simulators that are shut down |
| `--json` |  |  | `false` | Emit JSON instead of a table |

### `doctor` flags

| Flag | Aliases | Env vars | Default | Description |
|---|---|---|---|---|
| `--json` |  |  | `false` | Emit JSON instead of a report |

### `wda update` flags

| Flag | Aliases | Env vars | Default | Description |
|---|---|---|---|---|
| `--check` |  |  | `false` | Only check if update is available, don't install |

### `skills install` flags

| Flag | Aliases | Env vars | Default | Description |
|---|---|---|---|---|
| `--dir` |  |  |  | Directory to write SKILL.md into (default: ~/.claude/skills/maestro-runner) |
| `--print` |  |  | `false` | Print the skill to stdout instead of installing it |
| `--force` |  |  | `false` | Overwrite an installed SKILL.md even when its version matches or it was not written by maestro-runner |

## Environment variables

### Bound to flags

A flag given on the command line wins over its environment variable.

| Variable | Flag | Command |
|---|---|---|
| `MAESTRO_PLATFORM` | `--platform` | global |
| `MAESTRO_DEVICE` | `--device` | global |
| `MAESTRO_DRIVER` | `--driver` | global |
| `APPIUM_URL` | `--appium-url` | global |
| `MAESTRO_APPIUM_SESSION_FILE` | `--appium-session-file` | global |
| `APPIUM_CAPS` | `--caps` | global |
| `MAESTRO_VERBOSE` | `--verbose` | global |
| `MAESTRO_APP_FILE` | `--app-file` | global |
| `MAESTRO_APP_FILE_SHA256` | `--app-file-sha256` | global |
| `MAESTRO_NO_APP_INSTALL` | `--no-app-install` | global |
| `MAESTRO_NO_DRIVER_INSTALL` | `--no-driver-install` | global |
| `MAESTRO_TEAM_ID` | `--team-id` | global |
| `DEVELOPMENT_TEAM` | `--team-id` | global |
| `MAESTRO_WDA_BUNDLE_ID` | `--wda-bundle-id` | global |
| `MAESTRO_WDA_URL` | `--wda-url` | global |
| `MAESTRO_REUSE_WDA` | `--reuse-wda` | global |
| `MAESTRO_START_EMULATOR` | `--start-emulator` | global |
| `MAESTRO_START_SIMULATOR` | `--start-simulator` | global |
| `MAESTRO_AUTO_START_EMULATOR` | `--auto-start-emulator` | global |
| `MAESTRO_SHUTDOWN_AFTER` | `--shutdown-after` | global |
| `MAESTRO_DRIVER_START_TIMEOUT` | `--driver-start-timeout` | global |
| `MAESTRO_NEW_COMMAND_TIMEOUT` | `--new-command-timeout` | global |
| `MAESTRO_ENV_FILE` | `--env-file` | `test` |
| `MAESTRO_PAUSE_ON_FAILURE` | `--pause-on-failure` | `test` |
| `MAESTRO_BROWSER` | `--browser` | `test`, `server` |
| `MAESTRO_USER_DATA_DIR` | `--user-data-dir` | `test`, `server` |
| `MAESTRO_WINDOW_SIZE` | `--window-size` | `test`, `server` |
| `MAESTRO_WAIT_FOR_IDLE_TIMEOUT` | `--wait-for-idle-timeout` | `test`, `server` |
| `MAESTRO_STEP_DELAY` | `--step-delay` | `test` |
| `MAESTRO_CONDITION_TIMEOUT` | `--condition-timeout` | `test` |
| `MAESTRO_FIND_TIMEOUT` | `--find-timeout` | `test` |
| `MAESTRO_DISABLE_ANIMATIONS` | `--disable-animations` | `test` |
| `MAESTRO_INSECURE` | `--insecure` | `test` |
| `MAESTRO_TYPING_FREQUENCY` | `--typing-frequency` | `test` |
| `MAESTRO_UPDATE_SCREENSHOTS` | `--update-screenshots` | `test` |
| `MAESTRO_VIDEO` | `--video` | `test` |
| `MAESTRO_SERVER_HOST` | `--host` | `server` |
| `MAESTRO_SERVER_PORT` | `--port` | `server` |

### Standalone

Read directly with `os.Getenv`, with no flag.

| Variable | Effect | Code |
|---|---|---|
| `MAESTRO_RUNNER_HOME` | Home directory for drivers, caches and app downloads (otherwise the directory above the binary when it sits in a `bin/`, else the current directory) | `pkg/config/home.go` |
| `DO_NOT_TRACK`, `MAESTRO_RUNNER_NO_TELEMETRY` | Set either to turn telemetry off | `pkg/telemetry/telemetry.go` |
| `MAESTRO_RUNNER_TELEMETRY_DEBUG` | Print the telemetry event to stderr instead of sending it | `pkg/telemetry/telemetry.go` |
| `MAESTRO_RUNNER_TELEMETRY_URL` | Override the telemetry endpoint | `pkg/telemetry/telemetry.go` |
| `MAESTRO_RUNNER_NO_UPDATE_CHECK` | Turn the new-version check off | `pkg/cli/update.go` |
| `NO_COLOR` | Disable ANSI colors (as `--no-ansi`) | `pkg/cli/test.go` |
| `ANDROID_HOME`, `ANDROID_SDK_ROOT`, `ANDROID_SDK_HOME` | Where to find the Android SDK (`adb`, `emulator`) | `pkg/emulator`, `pkg/device`, `pkg/cli` |
| `DEVICEFARM_DEVICE_UDID` | Set on AWS Device Farm; turns `--android-tcp-forward` on | `pkg/cli/android.go` |
| `SAUCE_USERNAME`, `SAUCE_ACCESS_KEY` | Sauce Labs credentials when the `--appium-url` has none | `pkg/cloud/saucelabs.go` |
| `CI`, `MAESTRO_NO_SANDBOX` | Either one launches Chrome with `--no-sandbox` (web) | `pkg/driver/browser/cdp/driver.go` |
| `MAESTRO_RUNNER_IOS_INSTALLER` | iOS real-device app installer: unset tries `devicectl` then go-ios; `devicectl` or `zipconduit` to pick one | `pkg/iosinstall/iosinstall.go` |
| `MAESTRO_APKSIM_INSTANCE` | apksim instance name when the device does not report one | `pkg/apksim/instance.go` |
| `PYTEST_XDIST_WORKER`, `MAESTRO_WORKER_ID` | Worker id printed in `server` request logs (default `master`) | `pkg/server/server.go` |
| `MAESTRO_CLOUD_DEBUG`, `MAESTRO_LOOPBACK_OUT` | Debug-only loopback cloud provider (needs a localhost `--appium-url`) and its output directory | `pkg/cloud/loopback.go` |

Driver diagnostics and escape hatches, not a stable interface (see the code for each): `MAESTRO_DISABLE_HIT_TEST`, `MAESTRO_CDP_IFRAME_FILL`, `MAESTRO_DEVICELAB_LAZY_RETRY`, `MAESTRO_DEVICELAB_SETTLE_DIAG`, `MAESTRO_DEVICELAB_STUCK_SETTLE_MS`, `MAESTRO_DEVICELAB_TAP_CHANGE_WAIT_MS`, `DEVICELAB_ANDROID_AGENT_BIND` (DeviceLab Android, `pkg/driver/devicelab`); `DEVICELAB_IOS_AGENT_BUNDLE_ID`, `DEVICELAB_IOS_AGENT_DEVICE_DIR`, `DEVICELAB_IOS_AGENT_BIND`, `DEVICELAB_IOS_AGENT_DIR`, `DEVICELAB_IOS_AGENT_KEEP`, `DEVICELAB_IOS_AGENT_LAUNCH`, `DEVICELAB_IOS_AUTO_ALERTS`, `DEVICELAB_IOS_FAST_CLEARSTATE`, `DEVICELAB_IOS_SIM_PREFS`, `DEVICELAB_IOS_RUNNER_ARTIFACTS_DIR`, `DL_AGENT_SNAPSHOT_MAX_DEPTH`, `DL_IOS_INSPECTOR_APP`, `DL_IOS_INSPECTOR_SOCKET`, `DL_IOS_INSPECTOR_WATCH`, `DL_IOS_LOST_TOUCH`, `DL_IOS_QUIESCENCE`, `DL_IOS_WEB_READY` (DeviceLab iOS, `pkg/driver/devicelab_ios*`); `MAESTRO_WDA_DEST_ARCH`, `MAESTRO_WDA_HOSTED_FRAMES`, `MAESTRO_WDA_SNAPSHOT_MAX_DEPTH` (WDA, `pkg/driver/wda`).

## Workspace `config.yaml`

Given with `--config` (`pkg/config/config.go`). When a directory of flows is run, its own `config.yaml` or `config.yml` is also read for `flows` and `executionOrder` (`pkg/validator/validator.go`).

| Key | Type | Description |
|---|---|---|
| `appId` | string | App bundle ID or package name |
| `flows` | list of globs | Flows to run from the directory |
| `includeTags` | list | Only run flows with these tags |
| `excludeTags` | list | Skip flows with these tags |
| `env` | map | Variables for every flow |
| `platform` | string or map | Target platform (`android`, `ios`, `web`), or Maestro's per-platform map: `platform: {android: {disableAnimations: true}, ios: {disableAnimations: true}}` |
| `device` | string | Target device |
| `waitForIdleTimeout` | int (ms) | Wait for device idle (0 = disabled, default 200) |
| `executionOrder.flowsOrder` | list | Flows to run first, in this order, by `name:` (or file name without extension) |
| `executionOrder.continueOnFailure` | bool | `false` stops the ordered flows at the first failure; flows outside the list still run (Maestro default `true`) |

## Flow header

The YAML document before `---` in a flow file (`pkg/flow/flow.go`, `pkg/flow/parser.go`).

| Field | Type | Description |
|---|---|---|
| `appId` | string | App bundle ID or package name |
| `url` | string | Web app URL (alternative to `appId`) |
| `name` | string | Flow name (also used by `executionOrder.flowsOrder`) |
| `tags` | list | Tags for `--include-tags` / `--exclude-tags` |
| `env` | map | Variables for this flow |
| `timeout` | int (ms) | Flow timeout |
| `commandTimeout` | int (ms) | Default timeout for every command (overrides the driver default and `--find-timeout`) |
| `waitForIdleTimeout` | int (ms) | Wait for device idle; unset = global, 0 = disabled |
| `disableAnimations` | bool | Switch device animations off for this flow; unset = global |
| `typingFrequency` | int (keys/s) | Typing speed; unset = global |
| `stepDelay` | int (ms) | Pause between top-level steps; unset = global, 0 = none |
| `properties` | map | Custom key/values emitted as JUnit testcase properties |
| `failOnConsoleError` | bool | Web only: fail the flow on any `console.error` or uncaught JS exception |
| `suite` | bool | Run each `runFlow` as a flow of its own |
| `onFlowStart` | steps | Steps run before the flow's commands |
| `onFlowComplete` | steps | Steps run after the flow's commands |

## Step types

Every `StepType` constant in `pkg/flow/step.go`, by its group there. For the arguments of each step see the [flow commands documentation](https://open.devicelab.dev/maestro-runner/docs/flow-commands).

| Group | Steps |
|---|---|
| Navigation & Interaction | `tapOn`, `doubleTapOn`, `longPressOn`, `tapOnPoint`, `dragAndDrop`, `swipe`, `scroll`, `scrollUntilVisible`, `back`, `hideKeyboard`, `openNotifications`, `acceptAlert`, `dismissAlert` |
| Text | `inputText`, `inputRandom`, `inputRandomEmail`, `inputRandomNumber`, `inputRandomPersonName`, `inputRandomText`, `eraseText`, `copyTextFrom`, `pasteText`, `setClipboard` |
| Assertions | `assertVisible`, `assertNotVisible`, `assertTrue`, `assertCondition`, `assertNoDefectsWithAI`, `assertWithAI`, `extractTextWithAI`, `extendedWaitUntil` |
| App Management | `launchApp`, `stopApp`, `killApp`, `clearState`, `clearKeychain`, `setPermissions` |
| Device Control | `setLocation`, `setOrientation`, `setAirplaneMode`, `toggleAirplaneMode`, `setDarkMode`, `toggleDarkMode`, `assertDarkMode`, `assertLightMode`, `travel`, `openLink`, `openBrowser` |
| Flow Control | `repeat`, `retry`, `runFlow`, `runScript`, `runShell`, `evalScript`, `evalBrowserScript`, `runBrowserScript`, `evalWebViewScript`, `runWebViewScript`, `getConsoleLogs`, `clearConsoleLogs`, `assertNoJSErrors` |
| Browser State (web-only) | `setCookies`, `getCookies`, `saveAuthState`, `loadAuthState` |
| Browser File & Permissions (web-only) | `uploadFile`, `waitForDownload`, `grantPermissions`, `resetPermissions` |
| Browser Tab Management (web-only) | `openTab`, `switchTab`, `closeTab` |
| Browser Network Interception (web-only) | `mockNetwork`, `blockNetwork`, `setNetworkConditions`, `waitForRequest`, `clearNetworkMocks` |
| Media | `takeScreenshot`, `assertScreenshot`, `startRecording`, `stopRecording`, `addMedia`, `removeMedia` |
| Queries | `isKeyboardVisible` |
| Other | `sleep`, `pressKey`, `waitForAnimationToEnd`, `wait`, `defineVariables` |
