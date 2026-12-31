# Language Clients

maestro-runner exposes two official clients that wrap the [REST API Server](../rest-api-server.md).
Both let you write Maestro tests in code instead of YAML — with IDE autocomplete,
type checking, and the Page Object Model pattern — while reusing the exact same
drivers, selectors, and assertions as the CLI.

## Clients

- [TypeScript](typescript.md) — `MaestroClient` for Node.js test runners (Jest, Vitest, Playwright).
- [Python](python.md) — `MaestroClient` for pytest-based E2E suites, with built-in `pytest-xdist` parallel support.

## How they fit together

```
┌──────────────┐   JSON over HTTP   ┌────────────────────────┐   Maestro steps   ┌──────────────┐
│ TS / Python  │ ─────────────────▶ │  maestro-runner server  │ ────────────────▶ │ Android/iOS/ │
│   client     │                    │  (maestro-runner server)│                   │   Web device │
└──────────────┘                    └────────────────────────┘                   └──────────────┘
```

Every client call maps to a session endpoint (`POST /session`, `POST /session/{id}/execute`,
`GET /session/{id}/screenshot`, …). Start the server once, then drive it from either client:

```bash
maestro-runner server --port 9999
```

The server listens on `127.0.0.1` only by default. To accept clients on other machines, pass `--host 0.0.0.0` (or set `MAESTRO_SERVER_HOST`); the server has no authentication, so only do that on a network you trust. The server prints each step it receives to its console, including the text of `inputText`; keep real passwords out of steps or keep the output private.

## Common setup

Both clients share the same environment variables:

| Variable             | Default                  | Description                       |
|----------------------|--------------------------|-----------------------------------|
| `MAESTRO_SERVER_URL` | `http://127.0.0.1:9999`  | Base URL of the running server    |
| `MAESTRO_PLATFORM`   | `android`                | Target platform (`android`/`ios`/`web`) |
| `MAESTRO_RUNNER_BIN` | `../../maestro-runner`   | Path to the `maestro-runner` binary (used to auto-start a server in tests) |
| `MAESTRO_DEVICE_ID`  | unset                    | Device serial/UDID for the auto-started server and session |
| `MAESTRO_DRIVER`     | `uiautomator2`           | `--driver` passed to the auto-started server |

The client libraries read **no** environment variables; these are read only by the
bundled test harnesses (`client/python/tests/conftest.py`, `client/typescript/tests/setup.ts`).
Note the harness default driver `uiautomator2` differs from the CLI default (`devicelab`
on Android and iOS). Python's parallel (`pytest -n`) mode ignores `MAESTRO_DEVICE_ID` and
`MAESTRO_DRIVER`; it assigns devices from `adb devices` by worker index.

## Smoke test without a device

The `mock` platform runs a fake driver, so you can check a client install with no
emulator or simulator:

```bash
maestro-runner server --port 9999
# then create a session with capabilities {"platformName": "mock"}
```

## Server lifecycle

- **Check it is up:** `curl http://127.0.0.1:9999/status` returns `{"status":"ok","sessions":N}`.
- **Sessions:** `POST /session` takes `platformName` (required), `deviceId`, `appId`, `driver`.
  Always call `close()` (Python: use `with`; TS: `try/finally`): it sends `DELETE /session/{id}`,
  which stops the driver and releases the device.
- **Stop the server:** Ctrl+C or `SIGTERM`; it cleans up every open session before exiting.
  The test harnesses reuse a server already answering `/status` (Python: single-worker mode only); otherwise they start one and
  stop it at the end (Python fixture `proc.terminate()`, TS `teardown()`).

## One run per device

A device can be driven by only one maestro-runner process at a time. On Android
(`uiautomator2`, `devicelab`) the owner is recorded in a PID file next to the driver socket;
on iOS the device's driver port must be free. A second session or run on the same device fails
with `device <id> is already in use` (iOS: `device <id> is in use (port N already bound)`).
The device is released when the session is closed or the server exits. A lock left by a crashed
process is ignored automatically once that process is gone, so no manual cleanup is needed.

## Troubleshooting

| Symptom | Cause / fix |
|---------|-------------|
| `Connection refused` | No server at `MAESTRO_SERVER_URL`. Start `maestro-runner server` or check the port. |
| `SessionError: Failed to create session: ... platformName is required` | Pass `platformName` in the capabilities. |
| `SessionError: ... already in use` | Another run or a leftover server holds the device. Stop it (check `/status`), or target another device with `deviceId`. |
| `SessionError: No active session` | Python: pass `capabilities=` to the constructor. TS: call `createSession()` first. |
| `MaestroError` on `runScript`/`evalScript`/`assertScreenshot`/`assertWithAI`/`runWebViewScript` | The REST server rejects these step types for now. |
| Parallel runs collide | Give each worker its own server port and device (the harnesses do this for `pytest -n` and Jest workers). |
