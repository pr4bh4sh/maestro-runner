# REST API Server

`maestro-runner server` runs steps over HTTP. A client opens a session on a device or a browser, sends steps as JSON, and closes the session. The [TypeScript and Python clients](clients/README.md) use this API.

## Security

**The server has no authentication.** By default it listens on `127.0.0.1` only. With `--host 0.0.0.0`, anyone who can reach the port can use it: do that only on a trusted network, or block the port with a firewall.

Neither the default nor a firewall stops a web page that is open in a browser on the server machine. Such a page can send requests to `127.0.0.1:9999`, and the server accepts them. Do not browse untrusted sites on that machine while the server runs.

Web sessions raise the stakes. A client can:

- open any URL that the server machine can open, including `file://` paths and internal sites, and read the page
- run its own JavaScript in the page with `evalBrowserScript`
- with `--user-data-dir`, act with the cookies and logins stored in that profile

Use a separate profile directory for tests, never your own browser profile.

The server prints every step it receives to its console, including the text of `inputText`. Nothing is redacted, so keep real passwords out of steps or keep the output private.

## Start the server

```bash
maestro-runner server
maestro-runner server --port 8080
maestro-runner --driver uiautomator2 server
maestro-runner server --browser chrome --window-size 390x844
```

| Flag | Description | Env var |
|------|-------------|---------|
| `--port` | Port to listen on (default `9999`) | `MAESTRO_SERVER_PORT` |
| `--host` | Address to listen on (default `127.0.0.1`; `0.0.0.0` accepts other machines) | `MAESTRO_SERVER_HOST` |
| `--wait-for-idle-timeout` | How long to wait for the device to be idle, in ms (default `200`, `0` = off). Same flag as `test`. On iOS only `0` has an effect | `MAESTRO_WAIT_FOR_IDLE_TIMEOUT` |
| `--headed` | Show the browser window (default is headless) | |
| `--browser` | `chrome`, `chromium` or a path to the binary (default: a downloaded Chromium) | `MAESTRO_BROWSER` |
| `--window-size`, `--screen-size` | Browser viewport as `WxH` (default `1280x800`) | `MAESTRO_WINDOW_SIZE` |
| `--user-data-dir` | Chrome profile directory to keep between web sessions | `MAESTRO_USER_DATA_DIR` |

These flags apply to every session. The server also reads these global flags, given before `server`: `--driver`, `--app-file`, `--appium-url` and `--team-id`. Other global flags have no effect on sessions. That includes `--platform`, `--device`, `--caps`, `--wda-url` and `--reuse-wda`.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/status` | Server status and number of open sessions |
| `POST` | `/session` | Create a session |
| `POST` | `/session/{id}/execute` | Run one step |
| `GET` | `/session/{id}/screenshot` | Screenshot (PNG) |
| `GET` | `/session/{id}/source` | View hierarchy: XML or JSON, see `Content-Type` |
| `GET` | `/session/{id}/device-info` | Device information |
| `DELETE` | `/session/{id}` | Close the session (returns 204) |

Errors are JSON: `{"error": "..."}`. An unknown session returns 404.

## Create a session

```bash
curl -X POST http://127.0.0.1:9999/session \
  -d '{"platformName":"android","deviceId":"emulator-5554","appId":"com.example.app"}'
```

```json
{"sessionId": "9f3e..."}
```

| Field | Description |
|-------|-------------|
| `platformName` | Required: `android`, `ios` or `web` |
| `deviceId` | Device serial or UDID. Left out, the server picks a connected device. Not used for `web` |
| `appId` | Package name or bundle ID. For `web`, the URL to open. `${...}` in the URL is refused with 400 |
| `driver` | Driver for this session. Left out, the server's `--driver` applies, then the platform default. Not used for `web` |

| Platform | Drivers |
|----------|---------|
| `android` | `devicelab` (default), `uiautomator2`, `appium` |
| `ios` | `devicelab` (default), `wda`, `devicelab-legacy` |
| `web` | Chrome or Chromium |

- The `mock` platform (or `"driver": "mock"`) is for trying out a client. It touches no device and reports success for every step without doing anything, so a passing result there means nothing.
- Appium works for Android only, and the device must be visible to `adb` on the server machine. On iOS, `appium` is not supported: the server starts WebDriverAgent instead.
- `--user-data-dir` allows one web session at a time, because Chrome locks its profile.

If the client disconnects while the session is being created, the server closes the session. If the connection drops while the answer is being sent, the session stays open until the server restarts. For `web`, creating a session fails if the page has not finished loading after 60 seconds.

## Run a step

```bash
curl -X POST http://127.0.0.1:9999/session/$SESSION_ID/execute \
  -d '{"type":"tapOn","selector":"Login"}'
```

```json
{"success": true, "duration": 123456789, "message": "..."}
```

`duration` is in nanoseconds. The result can also hold `element` (the element the step used) and `data` (a value, such as the result of `evalBrowserScript`). A step that fails still returns HTTP 200, with `"success": false`. A malformed step or an unsupported step type returns 400.

A selector is a string (`"Login"`) or an object (`{"id":"login_btn","enabled":true}`).

Send the steps of one session one at a time.

### Step types

Not every YAML command works here. The server accepts:

- Touch: `tapOn`, `doubleTapOn`, `longPressOn`, `tapOnPoint`, `swipe`, `scroll`, `scrollUntilVisible`, `dragAndDrop`
- Text and keys: `inputText`, `inputRandom`, `eraseText`, `copyTextFrom`, `pasteText`, `setClipboard`, `pressKey`, `back`, `hideKeyboard`, `isKeyboardVisible`
- Checks: `assertVisible`, `assertNotVisible`
- App: `launchApp`, `stopApp`, `killApp`, `clearState`, `clearKeychain`, `setPermissions`, `resetPermissions`, `openLink`, `openBrowser`
- Device: `setLocation`, `setOrientation`, `setDarkMode`, `setAirplaneMode`, `toggleAirplaneMode`, `openNotifications`, `acceptAlert`, `dismissAlert`
- WebView: `evalWebViewScript`
- Browser: `evalBrowserScript`, `switchTab`, `closeTab`, `getConsoleLogs`, `clearConsoleLogs`, `assertNoJSErrors`, `mockNetwork`, `setNetworkConditions`
- Other: `waitForAnimationToEnd`, `takeScreenshot`

`runScript`, `evalScript`, `assertScreenshot` and `runWebViewScript` run only in YAML flows; the server answers them with 400. `runWebViewScript` reads its file on the server machine, so send the script inline with `evalWebViewScript`.

`assertWithAI`, `extractTextWithAI` and `assertNoDefectsWithAI` are not supported anywhere. The YAML parser accepts them, but no driver runs them, so they fail in YAML flows too (or are skipped when `optional: true`), and the server answers them with 400.

An accepted step can still fail when the session's driver does not support it. `sleep`, `assertTrue` and `assertCondition` are accepted too, but no driver runs them, so they always fail.

A step goes straight to the driver, not through the YAML flow engine. So `${...}` variables are not replaced, and `output` does not store a variable: read `data` from the result instead.
