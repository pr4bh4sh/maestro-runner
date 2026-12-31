# Python Client Tutorial

The Python client wraps the maestro-runner [REST API Server](../rest-api-server.md)
so you can drive Android, iOS, and Web devices from pytest — with the same selectors and
assertions as YAML flows. It adds first-class parallel execution via `pytest-xdist`,
where each worker spins up its own server and targets its own device automatically.

Source: [`client/python`](../../client/python).

## 1. Prerequisites

- A built `maestro-runner` binary on your `PATH` (or set `MAESTRO_RUNNER_BIN` to its path).
- Python 3.9+.
- An emulator/simulator/device available, **or** let the tests auto-start a server.

## 2. Install

```bash
cd client/python
python3 -m venv .venv && source .venv/bin/activate
pip install -e ".[dev]"
```

This installs the client from your checkout of this repository. The Python client is
**not published to PyPI**: `pip install maestro-runner` from the registry does not give you
this package. To use it from another project, install it from the checkout path instead
(`pip install /path/to/maestro-runner/client/python`). The distribution name is
`maestro-runner` (v0.1.0); import the client with:

```python
from maestro_runner import MaestroClient
```

## 3. Start the server (or let the tests do it)

Start the REST server once, in a separate terminal:

```bash
maestro-runner server --port 9999
```

> The pytest device suites can auto-start a server per worker (see Parallel mode below),
> so you only need to start it manually for your own scripts.

## 4. Your first script

The client is a context manager: pass `capabilities` to create the session immediately,
and it closes on exit.

```python
from maestro_runner import MaestroClient

with MaestroClient(
    "http://127.0.0.1:9999",
    capabilities={"platformName": "android", "appId": "com.example.app"},
) as c:
    c.launch_app("com.example.app", clear_state=True)
    c.tap(id="email")                     # focus the field first...
    c.input_text("user@example.com")      # ...then type into the focused field
    c.tap(id="password")
    c.input_text("secret")
    c.tap(text="Sign in")
    c.assert_visible(text="Welcome", timeout_ms=10000)

    info = c.device_info()
    print(f"Device: {info.device_name} ({info.platform} {info.os_version})")
```

`input_text(text, *, label=None)` types into whichever field has focus; it takes no
selector, so tap the field first.

The session is created only from the `capabilities` argument of `MaestroClient(...)`;
there is no public `create_session` method. Without capabilities, step calls raise
`SessionError`. Outside a `with` block, call `close()` yourself:

```python
c = MaestroClient(
    "http://127.0.0.1:9999",
    capabilities={"platformName": "android"},
    timeout=60.0,  # HTTP timeout per request, in seconds
)
try:
    ...
finally:
    c.close()
```

## 5. Selectors

Element methods take keyword-only selector arguments. Each method accepts only the
arguments marked for it; anything else is a `TypeError`.

| Argument                                   | Type              | `tap` | `long_press` | `assert_visible` / `assert_not_visible` | `element_exists` |
|--------------------------------------------|-------------------|:-----:|:------------:|:---------------------------------------:|:----------------:|
| `text`                                     | `str`             |  ✓    |      ✓       |                   ✓                     |        ✓         |
| `id`                                       | `str`             |  ✓    |      ✓       |                   ✓                     |        ✓         |
| `selector`                                 | `ElementSelector` |  ✓    |      ✓       |                   ✓                     |                  |
| `label`                                    | `str`             |  ✓    |      ✓       |                   ✓                     |                  |
| `index`                                    | `int`             |  ✓    |              |                                         |                  |
| `enabled` / `checked` / `focused` / `selected` | `bool`        |  ✓    |              |                                         |                  |
| `long_press`                               | `bool`            |  ✓    |              |                                         |                  |
| `wait_until_visible`                       | `bool`            |  ✓    |              |                                         |                  |
| `retry_if_no_change`                       | `bool`            |  ✓    |              |                                         |                  |
| `optional`                                 | `bool`            |  ✓    |              |                                         |                  |
| `timeout_ms`                               | `int`             |       |              |                   ✓                     |                  |

- `text` matches visible text; `id` matches the resource id / accessibility id.
- `selector` must be an `ElementSelector` instance (`from maestro_runner import ElementSelector`),
  not a plain dict. Use it for fields the keyword arguments don't cover, such as `css`,
  `traits`, or relative selectors (`below`, `child_of`, ...).
- `optional=True` returns a failed `ExecutionResult` instead of raising `StepError`.
- `element_exists` never raises on a missing element; it returns `bool`.

Example:

```python
from maestro_runner import ElementSelector

c.tap(id="com.example.app:id/submit", enabled=True)
c.tap(selector=ElementSelector(text="Item", below=ElementSelector(text="Header")))
c.assert_visible(text="Saved", timeout_ms=10000)
```

## 6. Page Object Model

Encapsulate screens behind page objects for maintainable suites:

```python
# pages.py
class ContactListPage:
    def __init__(self, client):
        self.client = client

    def launch(self, clear=False):
        self.client.launch_app("com.example.app", clear_state=clear)

    def open_create_contact(self):
        self.client.tap(text="Add contact")
        return ContactEditPage(self.client)

    def assert_contact_visible(self, name):
        self.client.assert_visible(text=name)


class ContactEditPage:
    def __init__(self, client):
        self.client = client

    def _fill(self, field_id, value):
        self.client.tap(id=field_id)  # input_text types into the focused field
        self.client.input_text(value)

    def set_first_name(self, v):
        self._fill("first_name", v)

    def set_last_name(self, v):
        self._fill("last_name", v)

    def set_phone(self, v):
        self._fill("phone", v)

    def save(self):
        self.client.tap(text="Save")
```

```python
# test_add_contact.py
from maestro_runner import MaestroClient
from pages import ContactListPage, ContactEditPage

def test_add_contact():
    with MaestroClient("http://127.0.0.1:9999",
                       capabilities={"platformName": "android"}) as c:
        lst = ContactListPage(c)
        lst.launch(clear=True)
        edit = lst.open_create_contact()
        edit.set_first_name("Alice")
        edit.set_last_name("Tester")
        edit.set_phone("5550100")
        edit.save()
        lst.assert_contact_visible("Alice Tester")
```

## 7. Advanced calls

```python
# Self-healing: try each selector in order, stop at the first match.
c.tap_first_match(
    [{"text": "Continue"}, {"id": "continue_button"}, {"text": "Next"}],
    step="dismiss onboarding",
)

# Tap a coordinate.
c.tap_on_point("50%,50%", long_press=True)

# Swipe on an element or direction.
c.swipe_on(text="Feed", direction="UP", duration_ms=500)
c.swipe("DOWN", duration_ms=400)

# Screenshot / view hierarchy as raw data.
png = c.screenshot()        # bytes
xml = c.view_hierarchy()    # str

# Device metadata.
info = c.device_info()
```

## 8. Running the suite

### Sequential (single device)

```bash
pytest tests/test_add_contact.py -v
```

### Parallel (multiple devices)

Run across several Android emulators with [pytest-xdist](https://pypi.org/project/pytest-xdist/).
Each worker auto-starts its own `maestro-runner` server on a unique port and targets a
specific device.

**Prerequisites:**

1. Two or more emulators running (`adb devices` lists them).
2. `pytest-xdist` installed (included in the `[dev]` extra).

**Run:**

```bash
# 2 emulators in parallel
pytest tests/test_add_contact.py -n 2 -v
```

Worker `gw0` gets the first device (e.g. `emulator-5554`) on port `9999`, `gw1` gets the
next device (e.g. `emulator-5556`) on port `10000`, and so on.

## 9. Environment variables

| Variable             | Default                  | Description                        |
|----------------------|--------------------------|------------------------------------|
| `MAESTRO_SERVER_URL` | `http://127.0.0.1:9999`  | Base URL (port used as starting port in parallel mode) |
| `MAESTRO_PLATFORM`   | `android`                | Target platform                    |
| `MAESTRO_RUNNER_BIN` | `../../maestro-runner`   | Path to the maestro-runner binary  |

## 10. Permissions & WebView

### set_permissions

Grant or deny app permissions mid-flow. Values are `"allow"`, `"deny"`, or `"unset"`;
shortcuts include `all`, `camera`, `contacts`, `phone`, `microphone`, `location`,
`storage`, `notifications`, `calendar`, `sms`, and more:

```python
c.set_permissions("com.example.app", {
    "camera": "allow",
    "microphone": "deny",
    # "all": "allow" grants every permission the app declares
})
```

An undeclared permission (one the app never requested) no longer fails the step — the
server skips it and logs it by name.

### reset_permissions

Resets all browser permissions (web platform only):

```python
c.reset_permissions()
```

### eval_webview_script / run_webview_script

Run JavaScript inside a mobile WebView (Android/iOS) via CDP — distinct from desktop
`evalBrowserScript`. `output` stores the return value in a flow variable:

```python
res = c.eval_webview_script(
    "document.querySelector('h1')?.innerText",
    output="title",
)
```

`run_webview_script` loads its file on the server machine, so the REST server rejects it
(`MaestroError`); send the script inline with `eval_webview_script`.

## 11. More step types

The client also wraps the most common gesture, media, device-control, and browser
step types. Every method below maps 1:1 to a server step type:

```python
# Gestures
c.double_tap_on(text="Star")
c.long_press_on(text="Item", duration_ms=800)
c.drag_and_drop(from_="Source", to="Target", hold_duration=1000)
c.scroll_until_visible(element={"text": "Footer"}, direction="DOWN", max_scrolls=5)

# Assertions & media
c.assert_screenshot(path="baseline.png", threshold_percentage=95)
c.take_screenshot(path="evidence.png")
c.copy_text_from(id="title")
c.paste_text()
c.set_clipboard("hello")

# Scripting
c.eval_script("console.log('hi')")
c.run_script(file="setup.js", env={"MODE": "test"})
c.eval_browser_script("window.scrollTo(0, 0)", output="ok")

# Device control
c.set_location("37.4219", "-122.0840")
c.set_airplane_mode(True)
c.toggle_airplane_mode()
c.set_network_conditions(offline=False, latency=200, download_speed=5000)
c.open_notifications()
c.set_dark_mode(True)
c.set_orientation("LANDSCAPE")

# Browser (web platform)
c.open_browser("https://example.com")
c.switch_tab(index=1)
c.close_tab()
c.get_console_logs("logs")
c.clear_console_logs()
c.assert_no_js_errors()
c.mock_network(
    url="https://api.example.com/user",
    method="GET",
    response={"status": 200, "body": '{"id":1}'},
)
```

> The REST server still rejects `run_script`, `eval_script`, `assert_screenshot`,
> `assert_with_ai` and `run_webview_script` with HTTP 400, so these five methods raise
> `MaestroError`. These step types run only in YAML flows, except `assert_with_ai`:
> no driver runs AI steps, so it fails in YAML flows too.

Not every server step type has a typed method — but `c.execute_step({"type": "...", ...})`
forwards any raw step dict to the server, which supports ~90 step types in total.

## Full API reference

See [`client/python/maestro_runner/client.py`](../../client/python/maestro_runner/client.py)
for the complete `MaestroClient` API, and the client
[`README.md`](../../client/python/README.md) for the install and run summary.
