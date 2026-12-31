# Drivers

Pick a driver with `--driver` (or `-d`). Leave it unset to take the platform default. On the [REST API Server](rest-api-server.md) the session request's `driver` field wins, then the server's `--driver`, then the platform default.

| Driver | Platform | Targets | Default? | Notes |
|--------|----------|---------|----------|-------|
| `devicelab` | Android | Emulators, real devices | Yes (Android) | On an [apksim](apksim.md) device it runs inside the app |
| `uiautomator2` | Android | Emulators, real devices | No | On an apksim device it is taken as `apksim` (drives from outside the app). On iOS, `uiautomator2` is treated as unset (→ `devicelab`) |
| `apksim` | Android | apksim devices only | No | Experimental; errors on a non-apksim device. See [apksim](apksim.md) |
| `devicelab` | iOS | Simulators, real iPhones | Yes (iOS) | Prebuilt devicelab-ios-agent |
| `devicelab-legacy` | iOS | Simulators only | No | The previous runner built from source; kept for comparison |
| `wda` | iOS | Simulators, real iPhones | No | WebDriverAgent. `--wda-url` attaches to a running WDA, `--reuse-wda` keeps it for the next run |
| `appium` | Android, iOS | Anything your Appium server or cloud reaches | No | Needs `--appium-url` and usually `--caps`. See [cloud providers](cloud-providers/README.md) |
| `cdp` | Web | Chrome / Chromium | Yes (web) | `--platform web`; other `--driver` values (except `appium` and `mock`) are ignored on web. `--browser` picks the binary, `--headed` shows the window |
| `mock` | Any | No device | No | `--platform mock` or `--driver mock`; for testing maestro-runner itself |

On apksim devices only `devicelab` (default) and `uiautomator2`/`apksim` are allowed; any other driver errors.

## CLI vs REST server

The CLI (`maestro-runner test`) and the REST server (`maestro-runner server`) build drivers through the same code, with these differences:

- **Appium on iOS.** The CLI runs `--driver appium` through the Appium driver on any platform. The server routes iOS sessions by platform first, so an iOS session with `driver: appium` starts WebDriverAgent instead of using Appium ([#55](https://github.com/pr4bh4sh/maestro-runner/issues/55)). Appium on Android works on both.
- **WDA flags.** The server does not pass `--wda-url` or `--reuse-wda` to sessions, so iOS `wda` sessions always build and start their own WDA ([#85](https://github.com/pr4bh4sh/maestro-runner/issues/85)).
- **apksim flags.** `--apksim-spare` and `--apksim-fast-idle` are `test`-only.
- **Parallel Appium sessions** (`--parallel N` with `--driver appium`) are a CLI feature; the server opens one driver per session.
