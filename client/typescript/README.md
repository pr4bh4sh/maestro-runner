# maestro-runner — TypeScript Client

TypeScript/JavaScript client for the [maestro-runner](../../README.md) REST API.

## Installation

```bash
cd client/typescript
npm install
```

## Quick Start

```ts
import { MaestroClient } from "maestro-runner";

const client = new MaestroClient("http://127.0.0.1:9999");
await client.createSession({ platformName: "android" });

try {
  await client.tap({ text: "Login" });
  await client.inputText("user@example.com");
  await client.assertVisible({ text: "Welcome" });
} finally {
  await client.close();
}
```

## Page Object Model

Tests use the Page Object Model pattern for maintainable E2E tests:

```ts
import { getClient, teardown } from "./setup";
import { ContactListPage } from "./pages/ContactListPage";

afterAll(() => teardown());

it("adds a contact", async () => {
  const client = await getClient();
  const contactList = new ContactListPage(client);

  await contactList.launch(true);
  const editPage = await contactList.openCreateContact();
  await editPage.setFirstName("Alice");
  await editPage.setLastName("Tester");
  await editPage.setPhone("5550100");
  await editPage.save();
  await contactList.assertContactVisible("Alice Tester");
});
```

## Running Tests

```bash
# Prerequisites for device tests: emulator/simulator running, maestro-runner server started
./maestro-runner --platform android server --port 9999

# Run unit tests only
npm run test:unit

# Run device tests
npm run test:device:android
npm run test:device:ios
```

## Environment Variables

| Variable              | Default                    | Description                     |
| --------------------- | -------------------------- | ------------------------------- |
| `MAESTRO_SERVER_URL`  | `http://127.0.0.1:9999`    | Server URL                      |
| `MAESTRO_PLATFORM`    | `android`                  | Target platform                 |
| `MAESTRO_RUNNER_BIN`  | `../../maestro-runner`     | Path to maestro-runner binary   |
| `MAESTRO_DEVICE_ID`   | unset (Android: `adb devices` by `JEST_WORKER_ID`) | Device for the auto-started server and session |
| `MAESTRO_DRIVER`      | `uiautomator2`             | `--driver` for the auto-started server |

These are read by the test harness (`tests/setup.ts`), not by the library:
`MaestroClient` reads no environment variables. `MAESTRO_DRIVER` defaults to
`uiautomator2`, unlike the CLI, whose Android/iOS default is `devicelab`. Each Jest
worker auto-starts its server on the `MAESTRO_SERVER_URL` port + `JEST_WORKER_ID` − 1
when none is answering there, and `teardown()` closes the session and kills that server.

## API Reference

### MaestroClient

| Method                | Description                            |
| --------------------- | -------------------------------------- |
| `createSession(caps)` | `POST /session`; must run before any step |
| `getSessionId()`      | Current session id, or `undefined`     |
| `close()`             | Delete the session (errors swallowed)  |
| `executeStep(step)`   | Send a raw step; returns the result without throwing on `success: false` |
| `openLink(link, label?)` | Open a URL / deep link (`openLink`) |
| `waitForAnimationToEnd(sleepMs?, threshold?, label?, timeoutMs?)` | Wait until the screen stops changing (`waitForAnimationToEnd`; server defaults 200 ms, 0.005, 15000 ms). Note `label` comes before `timeoutMs`. |
| `swipeOn({ text?, id?, direction?, durationMs?, label? })` | Swipe on an element (default `UP`, 400 ms) |
| `launchApp()`         | Launch an app                          |
| `stopApp()`           | Stop an app                            |
| `clearState()`        | Clear app state                        |
| `tap()`               | Tap on an element                      |
| `longPress()`         | Long-press on an element               |
| `tapOnPoint()`        | Tap on a coordinate                    |
| `inputText()`         | Type text                              |
| `eraseText()`         | Erase text                             |
| `pressKey()`          | Press a key                            |
| `back()`              | Press back button                      |
| `hideKeyboard()`      | Hide the keyboard                      |
| `scroll()`            | Scroll                                 |
| `swipe()`             | Swipe in a direction                   |
| `assertVisible()`     | Assert element is visible              |
| `assertNotVisible()`  | Assert element is not visible          |
| `elementExists()`     | Check if element exists (no throw)     |
| `tapFirstMatch()`     | Tap first matching selector            |
| `deviceInfo()`        | Get device information                 |
| `screenshot()`        | Get screenshot as ArrayBuffer          |
| `viewHierarchy()`     | Get view hierarchy XML                 |
| `setPermissions()`    | Grant/deny app permissions (`setPermissions`) |
| `resetPermissions()`  | Reset browser permissions (`resetPermissions`) |
| `evalWebViewScript()` | Run JS in a mobile WebView via CDP (`evalWebViewScript`) |
| `runWebViewScript()`  | Load & run a JS file in a mobile WebView; the REST server rejects it (`runWebViewScript`) |
| `doubleTapOn()`       | Double-tap on an element (`doubleTapOn`) |
| `longPressOn()`       | Long-press on an element (`longPressOn`) |
| `dragAndDrop()`       | Drag one element onto another (`dragAndDrop`) |
| `scrollUntilVisible()` | Scroll until an element appears (`scrollUntilVisible`) |
| `assertScreenshot()` | Visual regression assert (`assertScreenshot`) |
| `takeScreenshot()`    | Save a screenshot to disk (`takeScreenshot`) |
| `copyTextFrom()`      | Copy text from an element to clipboard (`copyTextFrom`) |
| `pasteText()`         | Paste clipboard text (`pasteText`) |
| `setClipboard()`      | Set clipboard contents (`setClipboard`) |
| `assertWithAI()`      | Not supported: no driver runs AI steps (`assertWithAI`) |
| `evalScript()`        | Run an inline JS snippet (`evalScript`) |
| `runScript()`         | Run a JS file with env vars (`runScript`) |
| `evalBrowserScript()` | Run JS in a desktop browser (`evalBrowserScript`) |
| `setLocation()`       | Set device GPS location (`setLocation`) |
| `setAirplaneMode()`   | Enable/disable airplane mode (`setAirplaneMode`) |
| `toggleAirplaneMode()` | Toggle airplane mode (`toggleAirplaneMode`) |
| `setNetworkConditions()` | Throttle/simulate network (`setNetworkConditions`) |
| `openNotifications()` | Open the notification shade (`openNotifications`) |
| `setDarkMode()`       | Enable/disable dark mode (`setDarkMode`) |
| `setOrientation()`    | Set screen orientation (`setOrientation`) |
| `openBrowser()`       | Open a URL in the desktop browser (`openBrowser`) |
| `switchTab()`         | Switch browser tab (`switchTab`) |
| `closeTab()`          | Close current browser tab (`closeTab`) |
| `getConsoleLogs()`    | Read browser console logs (`getConsoleLogs`) |
| `clearConsoleLogs()`  | Clear browser console logs (`clearConsoleLogs`) |
| `assertNoJSErrors()`  | Assert no console JS errors (`assertNoJSErrors`) |
| `mockNetwork()`       | Mock a network request (`mockNetwork`) |

The REST server still rejects `runScript`, `evalScript`, `assertScreenshot`,
`assertWithAI` and `runWebViewScript`, so these five methods throw `MaestroError`.
`runWebViewScript` reads its file on the server machine; use `evalWebViewScript` to send
the script inline. `assertWithAI` does not run in YAML flows either: no driver runs AI steps.

### Constructor

```ts
new MaestroClient(baseUrl = "http://127.0.0.1:9999", { timeout?: number })
```

`timeout` is the per-HTTP-request timeout in **milliseconds** (default `60_000`,
applied with `AbortSignal.timeout`). The options type also has `capabilities`, but the
constructor ignores it: call `createSession({ platformName, deviceId?, appId?, driver? })`.
`platformName` is required (`android`/`ios`/`web`/`mock`).

### ElementSelector

```ts
import { ElementSelector } from "maestro-runner";
await client.tap({ selector: new ElementSelector({ text: "Delete", below: { text: "Alice" } }) });
```

| Field | Type |
|-------|------|
| `text`, `id`, `css`, `traits` | `string` (`css` is for web) |
| `index` | `number` (sent as a string) |
| `enabled`, `checked`, `focused`, `selected` | `boolean` |
| `childOf`, `below`, `above`, `leftOf`, `rightOf`, `containsChild`, `insideOf` | nested `ElementSelectorInit` |

`toDict()` returns the JSON the server receives.

### Models

| Class | Fields | Factory |
|-------|--------|---------|
| `ExecutionResult` | `success`, `message?`, `durationNs`, `element?: ElementInfo`, `data?` | `ExecutionResult.fromDict()` |
| `ElementInfo` | `id`, `text`, `bounds`, `visible`, `enabled`, `focused`, `checked`, `selected` | `ElementInfo.fromDict()` |
| `DeviceInfo` | `platform`, `osVersion`, `deviceName`, `deviceId`, `isSimulator`, `screenWidth`, `screenHeight`, `appId` | `DeviceInfo.fromDict()` |

### Errors

All exported from the package root: `import { MaestroError, SessionError, StepError } from "maestro-runner"`.

| Error | Thrown when |
|-------|-------------|
| `MaestroError` | Base class; also any non-2xx HTTP response (`.statusCode` holds it). |
| `SessionError` | `createSession()` fails, or a call is made with no active session. |
| `StepError` | A typed method's step returns `success: false` and was not `optional`. |

Any step type not listed here can still be sent via `executeStep({ type: "...", ... })` —
the client forwards the raw step dict straight to the server, which supports ~90 step
types in total.
