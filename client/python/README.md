# maestro-runner Python Client

Python client for the `maestro-runner` REST API server.

## Installation

```bash
pip install -e .
```

## Quick Start

```python
from maestro_runner import MaestroClient

# Start maestro-runner server first:
#   maestro-runner server --port 9999

with MaestroClient(
    "http://127.0.0.1:9999",
    capabilities={"platformName": "android", "appId": "com.example.app"},
) as c:
    c.launch_app("com.example.app")
    c.tap(text="Login")
    c.input_text("user@example.com")
    c.assert_visible(text="Dashboard", timeout_ms=10000)

    info = c.device_info()
    print(f"Device: {info.device_name} ({info.platform} {info.os_version})")
```

## Running Tests

### Sequential (single device)

```bash
cd client/python
python3 -m venv .venv && source .venv/bin/activate
pip install -e ".[dev]"

pytest tests/test_add_contact.py -v
```

### Parallel (multiple devices)

Run tests in parallel across multiple Android emulators using
[pytest-xdist](https://pypi.org/project/pytest-xdist/). Each worker
automatically starts its own `maestro-runner` server on a unique port and
targets a specific device.

**Prerequisites:**

1. Two or more Android emulators running (`adb devices` shows them).
2. `pytest-xdist` installed:

   ```bash
   pip install pytest-xdist
   ```

**Run with `-n <workers>`:**

```bash
# Run on 2 emulators in parallel
pytest tests/test_add_contact.py -n 2 -v
```

Worker `gw0` gets the first device (e.g. `emulator-5554`) on port 9999,
`gw1` gets the second device (e.g. `emulator-5556`) on port 10000, and so on.

**Environment variables:**

| Variable             | Default                  | Description                        |
|----------------------|--------------------------|------------------------------------|
| `MAESTRO_SERVER_URL` | `http://127.0.0.1:9999`  | Base URL (port used as starting port in parallel mode) |
| `MAESTRO_PLATFORM`   | `android`                | Target platform                    |
| `MAESTRO_RUNNER_BIN` | `../../maestro-runner`   | Path to the maestro-runner binary  |
| `MAESTRO_DEVICE_ID`  | unset                    | Device serial/UDID for the auto-started server and session (single-worker only) |
| `MAESTRO_DRIVER`     | `uiautomator2`           | `--driver` for the auto-started server (single-worker only) |

These are read by the test harness (`tests/conftest.py`), not by the library:
`MaestroClient` reads no environment variables. `MAESTRO_DRIVER` defaults to
`uiautomator2`, unlike the CLI, whose Android/iOS default is `devicelab`. The
parallel (`-n`) branch passes neither `--driver` nor `--device`: it picks the
device from `adb devices` by worker index and uses the CLI's default driver.

## API

See `maestro_runner/client.py` for the full API. Highlights beyond the basics above:

```python
# Grant/deny app permissions (omitted appId falls back to the flow's appId)
c.set_permissions("com.example.app", {"camera": "allow", "microphone": "deny"})

# Reset browser permissions (web platform only)
c.reset_permissions()

# Run JavaScript inside a mobile WebView via CDP
c.eval_webview_script("document.title", output="title")
```

### Wrapped step types

| Method | Server step |
|--------|-------------|
| `set_permissions` / `reset_permissions` | `setPermissions` / `resetPermissions` |
| `eval_webview_script` / `run_webview_script` | `evalWebViewScript` / `runWebViewScript` |
| `double_tap_on` / `long_press_on` | `doubleTapOn` / `longPressOn` |
| `drag_and_drop` / `scroll_until_visible` | `dragAndDrop` / `scrollUntilVisible` |
| `assert_screenshot` / `take_screenshot` | `assertScreenshot` / `takeScreenshot` |
| `copy_text_from` / `paste_text` / `set_clipboard` | `copyTextFrom` / `pasteText` / `setClipboard` |
| `assert_with_ai` / `eval_script` / `run_script` | `assertWithAI` / `evalScript` / `runScript` |
| `eval_browser_script` | `evalBrowserScript` |
| `set_location` / `set_airplane_mode` / `toggle_airplane_mode` | `setLocation` / `setAirplaneMode` / `toggleAirplaneMode` |
| `set_network_conditions` / `open_notifications` | `setNetworkConditions` / `openNotifications` |
| `set_dark_mode` / `set_orientation` | `setDarkMode` / `setOrientation` |
| `open_browser` / `switch_tab` / `close_tab` | `openBrowser` / `switchTab` / `closeTab` |
| `get_console_logs` / `clear_console_logs` / `assert_no_js_errors` | `getConsoleLogs` / `clearConsoleLogs` / `assertNoJSErrors` |
| `mock_network` | `mockNetwork` |

The REST server still rejects `runScript`, `evalScript`, `assertScreenshot`,
`assertWithAI` and `runWebViewScript`, so the methods for these five raise `MaestroError`.
`runWebViewScript` reads its file on the server machine; use `evalWebViewScript` to send
the script inline. `assertWithAI` does not run in YAML flows either: no driver runs AI steps.

Every method maps to a server step type; any step not yet wrapped as a typed method can
still be sent via `c.execute_step({"type": "...", ...})`.

## API reference

### Constructor

```python
MaestroClient(base_url="http://127.0.0.1:9999", capabilities=None, timeout=60.0)
```

| Parameter | Description |
|-----------|-------------|
| `base_url` | Server URL; a trailing `/` is stripped. |
| `capabilities` | If given, `POST /session` runs in the constructor. Keys: `platformName` (required: `android`/`ios`/`web`/`mock`), `deviceId`, `appId`, `driver`. Without it, step and query calls raise `SessionError`. |
| `timeout` | Per-HTTP-request timeout in **seconds** (passed to `requests`). |

`session_id` (property) returns the current session id or `None`. `close()` deletes
the session (errors swallowed); the `with` block calls it for you.

### Core methods

All return `ExecutionResult` and accept a keyword-only `label=` unless noted.

| Method | Server step / endpoint |
|--------|------------------------|
| `execute_step(step: dict)` | `POST /session/{id}/execute`; returns the result without raising on `success=False` |
| `launch_app(app_id, *, clear_state=None, stop_app=None)` | `launchApp` |
| `stop_app(app_id)` / `clear_state(app_id)` | `stopApp` / `clearState` |
| `open_link(link)` | `openLink` |
| `tap(*, text, id, index, selector, long_press, wait_until_visible, retry_if_no_change, enabled, checked, focused, selected, optional)` | `tapOn` |
| `long_press(*, text, id, selector)` | `tapOn` with `longPress` |
| `tap_on_point(point, *, long_press=False)` | `tapOnPoint` (e.g. `"50%,50%"`) |
| `input_text(text)` | `inputText` |
| `erase_text(characters=None)` | `eraseText` |
| `press_key(code)` | `pressKey` |
| `back()` | `back` |
| `hide_keyboard(*, strategy=None)` | `hideKeyboard` |
| `wait_for_animation_to_end(*, sleep_ms=None, threshold=None, timeout_ms=None)` | `waitForAnimationToEnd` (server defaults: 200 ms, 0.005, 15000 ms) |
| `scroll()` | `scroll` |
| `swipe(direction, *, duration_ms=400)` | `swipe` |
| `swipe_on(*, text=None, id=None, direction="UP", duration_ms=400)` | `swipe` on an element |
| `assert_visible(*, text, id, selector, timeout_ms)` / `assert_not_visible(...)` | `assertVisible` / `assertNotVisible` |
| `element_exists(*, text=None, id=None)` | optional `assertVisible`; returns `bool`, never raises `StepError` |
| `tap_first_match(selectors, *, step="")` | tries each selector dict in order; raises `StepError` if none match |
| `device_info()` | `GET /session/{id}/device-info` → `DeviceInfo` |
| `screenshot()` | `GET /session/{id}/screenshot` → image `bytes` |
| `view_hierarchy()` | `GET /session/{id}/source` → `str` |

### ElementSelector

`from maestro_runner import ElementSelector`; pass it as `selector=`.

| Field | Type | Sent as |
|-------|------|---------|
| `text`, `id` | `str` | `text`, `id` |
| `index` | `int` | `index` (stringified) |
| `enabled`, `checked`, `focused`, `selected` | `bool` | same name |
| `css` | `str` | `css` (web) |
| `traits` | `str` | `traits` |
| `child_of`, `below`, `above`, `left_of`, `right_of`, `contains_child`, `inside_of` | `ElementSelector` | `childOf`, `below`, `above`, `leftOf`, `rightOf`, `containsChild`, `insideOf` |

```python
c.tap(selector=ElementSelector(text="Delete", below=ElementSelector(text="Alice")))
```

### Models

Dataclasses in `maestro_runner.models`, each with a `from_dict()` classmethod.

| Model | Fields |
|-------|--------|
| `ExecutionResult` | `success`, `message`, `duration_ns`, `element: ElementInfo \| None`, `data` |
| `ElementInfo` | `id`, `text`, `bounds`, `visible`, `enabled`, `focused`, `checked`, `selected` |
| `DeviceInfo` | `platform`, `os_version`, `device_name`, `device_id`, `is_simulator`, `screen_width`, `screen_height`, `app_id` |

### Exceptions

`MaestroError` is exported from `maestro_runner`; the subclasses live in
`maestro_runner.exceptions`:

```python
from maestro_runner.exceptions import MaestroError, SessionError, StepError
```

| Exception | Raised when |
|-----------|-------------|
| `MaestroError` | Base class; also any non-200 HTTP response (`.status_code` holds it). |
| `SessionError` | Session creation fails, or a call is made with no active session. |
| `StepError` | A typed method's step returns `success=False` and was not `optional`. |
