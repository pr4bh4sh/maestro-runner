# TypeScript Client Tutorial

The TypeScript client wraps the maestro-runner [REST API Server](../rest-api-server.md)
so you can drive Android, iOS, and Web devices from Node.js test runners (Jest, Vitest,
Playwright) using the same selectors and assertions as YAML flows — with full type safety.

Source: [`client/typescript`](../../client/typescript).

## 1. Prerequisites

- A built `maestro-runner` binary on your `PATH` (or set `MAESTRO_RUNNER_BIN` to its path).
- An emulator/simulator/device available, **or** let the tests auto-start a server.
- Node.js 18+ (uses the built-in `fetch`).

## 2. Install

The TypeScript client is **not published to npm**; you build it from a checkout of this
repository:

```bash
cd client/typescript
npm install      # dev dependencies (TypeScript, Jest, ...)
npm run build    # tsc: emits the compiled client under dist/
```

Run `npm run build` before importing the package: nothing under `dist/` exists until you
build.

> **Known issue:** `package.json` points `main`/`types` at `dist/index.js`, but `tsc`
> currently emits `dist/src/index.js` (`tsconfig.json` has `rootDir: "."`). Until that is
> fixed, importing the package by name fails to resolve; import the build output directly
> instead, e.g. `require("/path/to/maestro-runner/client/typescript/dist/src")`.

> **Not `npm install maestro-runner`.** The `maestro-runner` package on the npm registry
> is the CLI binary shim (v1.x, from `npm/maestro-runner/`); it exports no `MaestroClient`.
> This client (`client/typescript`, v0.1.0) has the same package name but is checkout-only.

To use the built client from your own project, install it from the checkout path:

```bash
npm install /path/to/maestro-runner/client/typescript
```

Then import it as:

```ts
import { MaestroClient } from "maestro-runner";
```

## 3. Start the server (or let the client tests do it)

Start the REST server once, in a separate terminal:

```bash
maestro-runner server --port 9999
# or pre-select a platform:
maestro-runner --platform android server --port 9999
```

> The device test suites (`npm run test:device:*`) can also auto-start the server
> using `MAESTRO_RUNNER_BIN`, so you only need to start it manually for unit tests or
> your own scripts.

## 4. Your first script

```ts
import { MaestroClient } from "maestro-runner";

const client = new MaestroClient("http://127.0.0.1:9999");

// Create a session before executing any steps.
await client.createSession({ platformName: "android" });

try {
  await client.launchApp("com.example.app", { clearState: true });
  await client.tap({ id: "email" });            // focus the field first...
  await client.inputText("user@example.com");   // ...then type into the focused field
  await client.tap({ id: "password" });
  await client.inputText("secret");
  await client.tap({ text: "Sign in" });
  await client.assertVisible({ text: "Welcome" });
} finally {
  // Always close the session to free the device.
  await client.close();
}
```

`createSession()` is required before any step. `close()` sends `DELETE /session/{id}`.
Wrap work in `try/finally` (or a context helper) so the session is always released.

`inputText(text, label?)` types into whichever field has focus; its second argument is a
step label, not a selector, so tap the field first.

The constructor is `new MaestroClient(baseUrl?, options?)`. `baseUrl` is a string
(default `http://127.0.0.1:9999`); `options.timeout` is the HTTP timeout per request in
**milliseconds** (default `60000`). The constructor does not create a session: a
`capabilities` value in `options` is ignored, so always call `createSession()`. The
exported `MaestroClientOptions` type also lists `baseUrl`, but the constructor does not
take an options object as its first argument; pass the URL string.

```ts
const client = new MaestroClient("http://127.0.0.1:9999", { timeout: 120_000 });
```

## 5. Selectors

Element methods take an options object. Each method accepts only the fields marked for
it; any other field is a type error.

| Field                                      | Type              | `tap` | `longPress` | `assertVisible` / `assertNotVisible` | `elementExists` |
|--------------------------------------------|-------------------|:-----:|:-----------:|:------------------------------------:|:---------------:|
| `text`                                     | `string`          |  ✓    |      ✓      |                  ✓                   |        ✓        |
| `id`                                       | `string`          |  ✓    |      ✓      |                  ✓                   |        ✓        |
| `selector`                                 | `ElementSelector` |  ✓    |      ✓      |                  ✓                   |                 |
| `label`                                    | `string`          |  ✓    |      ✓      |                  ✓                   |                 |
| `index`                                    | `number`          |  ✓    |             |                                      |                 |
| `enabled` / `checked` / `focused` / `selected` | `boolean`     |  ✓    |             |                                      |                 |
| `longPress`                                | `boolean`         |  ✓    |             |                                      |                 |
| `waitUntilVisible`                         | `boolean`         |  ✓    |             |                                      |                 |
| `retryIfNoChange`                          | `boolean`         |  ✓    |             |                                      |                 |
| `optional`                                 | `boolean`         |  ✓    |             |                                      |                 |
| `timeoutMs`                                | `number`          |       |             |                  ✓                   |                 |

- `text` matches visible text; `id` matches the resource id / accessibility id.
- `selector` must be an `ElementSelector` instance (`new ElementSelector({ ... })`), not a
  plain object. Use it for fields the options don't cover, such as `css`, `traits`, or
  relative selectors (`below`, `childOf`, ...).
- `optional: true` resolves with a failed `ExecutionResult` instead of throwing `StepError`.
- `elementExists` never throws on a missing element; it resolves to `boolean`.

Example:

```ts
import { ElementSelector } from "maestro-runner";

await client.tap({ id: "com.example.app:id/submit", enabled: true });
await client.tap({
  selector: new ElementSelector({ text: "Item", below: { text: "Header" } }),
});
await client.assertVisible({ text: "Saved", timeoutMs: 10000 });
```

## 6. Page Object Model

For maintainable suites, encapsulate screens behind page objects and reuse a shared
client. The repository's device tests follow this pattern:

```ts
// setup.ts
import { MaestroClient } from "maestro-runner";

let client: MaestroClient | undefined;

export async function getClient(): Promise<MaestroClient> {
  if (!client) {
    client = new MaestroClient(process.env.MAESTRO_SERVER_URL ?? "http://127.0.0.1:9999");
    await client.createSession({ platformName: process.env.MAESTRO_PLATFORM ?? "android" });
  }
  return client;
}

export async function teardown(): Promise<void> {
  if (client) {
    await client.close();
    client = undefined;
  }
}
```

```ts
// pages/ContactListPage.ts
import type { MaestroClient } from "maestro-runner";

export class ContactListPage {
  constructor(private readonly client: MaestroClient) {}

  async launch(clear = false): Promise<void> {
    await this.client.launchApp("com.example.app", { clearState: clear });
  }

  async openCreateContact() {
    await this.client.tap({ text: "Add contact" });
    return new ContactEditPage(this.client);
  }

  async assertContactVisible(name: string): Promise<void> {
    await this.client.assertVisible({ text: name });
  }
}

class ContactEditPage {
  constructor(private readonly client: MaestroClient) {}

  // inputText types into the focused field, so tap the field first.
  private async fill(id: string, v: string) {
    await this.client.tap({ id });
    await this.client.inputText(v);
  }

  async setFirstName(v: string) { await this.fill("first_name", v); }
  async setLastName(v: string)  { await this.fill("last_name", v); }
  async setPhone(v: string)     { await this.fill("phone", v); }
  async save()                  { await this.client.tap({ text: "Save" }); }
}
```

```ts
// tests/add-contact.test.ts
import { getClient, teardown } from "./setup";
import { ContactListPage } from "./pages/ContactListPage";

afterAll(() => teardown());

it("adds a contact", async () => {
  const client = await getClient();
  const list = new ContactListPage(client);

  await list.launch(true);
  const edit = await list.openCreateContact();
  await edit.setFirstName("Alice");
  await edit.setLastName("Tester");
  await edit.setPhone("5550100");
  await edit.save();
  await list.assertContactVisible("Alice Tester");
});
```

## 7. Advanced calls

```ts
// Self-healing: try each selector in order, stop at the first match.
await client.tapFirstMatch([
  { text: "Continue" },
  { id: "continue_button" },
  { text: "Next" },
], "dismiss onboarding");

// Tap a coordinate.
await client.tapOnPoint("50%,50%", { longPress: true });

// Swipe on an element or direction.
await client.swipeOn({ text: "Feed", direction: "UP", durationMs: 500 });
await client.swipe("DOWN", 400);

// Screenshot / view hierarchy as raw data.
const png = await client.screenshot();        // ArrayBuffer
const xml = await client.viewHierarchy();     // string

// Device metadata.
const info = await client.deviceInfo();
console.log(info.deviceName, info.platform, info.osVersion);
```

## 8. Running the suite

```bash
# Unit tests (no device needed) — exercises the client against a mocked server.
npm run test:unit

# Device tests — require an emulator/simulator and a running server.
npm run test:device:android
npm run test:device:ios

# Animation-regression device test. Both scripts run the same file; the platform
# comes from MAESTRO_PLATFORM (default android), not from the script name.
npm run test:animation:android
MAESTRO_PLATFORM=ios MAESTRO_DEVICE_ID=<UDID> npm run test:animation:ios
```

`npm test`, `npm run test:device` and `npm run test:e2e` only print which script to use
and exit 1; run one of the scripts above instead.

Lint and type-check:

```bash
npm run lint
npm run build      # tsc — emits dist/ with type declarations
```

## 9. Environment variables

| Variable              | Default                    | Description                     |
| --------------------- | -------------------------- | ------------------------------- |
| `MAESTRO_SERVER_URL`  | `http://127.0.0.1:9999`    | Server URL                      |
| `MAESTRO_PLATFORM`    | `android`                  | Target platform                 |
| `MAESTRO_RUNNER_BIN`  | `../../maestro-runner`     | Path to maestro-runner binary   |

## 10. Permissions & WebView

### setPermissions

Grant or deny app permissions mid-flow. Values are `"allow"`, `"deny"`, or `"unset"`;
shortcuts include `all`, `camera`, `contacts`, `phone`, `microphone`, `location`,
`storage`, `notifications`, `calendar`, `sms`, and more. The flow's `appId` is used when
omitted, but the typed client requires it explicitly:

```ts
await client.setPermissions("com.example.app", {
  camera: "allow",
  microphone: "deny",
  // "all": "allow" grants every permission the app declares
});
```

An undeclared permission (one the app never requested) no longer fails the step — the
server skips it and logs it by name.

### resetPermissions

Resets all browser permissions (web platform only):

```ts
await client.resetPermissions();
```

### evalWebViewScript / runWebViewScript

Run JavaScript inside a mobile WebView (Android/iOS) via CDP — distinct from desktop
`evalBrowserScript`. `output` stores the return value in a flow variable:

```ts
const res = await client.evalWebViewScript(
  "document.querySelector('h1')?.innerText",
  { output: "title" },
);
```

`runWebViewScript` loads its file on the server machine, so the REST server rejects it
(`MaestroError`); send the script inline with `evalWebViewScript`.

## 11. More step types

The client also wraps the most common gesture, media, device-control, and browser
step types. Every method below maps 1:1 to a server step type:

```ts
// Gestures
await client.doubleTapOn({ text: "Star" });
await client.longPressOn({ text: "Item", durationMs: 800 });
await client.dragAndDrop({ from: "Source", to: "Target", holdDuration: 1000 });
await client.scrollUntilVisible({ element: { text: "Footer" }, direction: "DOWN", maxScrolls: 5 });

// Assertions & media
await client.assertScreenshot({ path: "baseline.png", thresholdPercentage: 95 });
await client.takeScreenshot({ path: "evidence.png" });
await client.copyTextFrom({ id: "title" });
await client.pasteText();
await client.setClipboard("hello");

// Scripting
await client.evalScript("console.log('hi')");
await client.runScript({ file: "setup.js", env: { MODE: "test" } });
await client.evalBrowserScript("window.scrollTo(0, 0)", { output: "ok" });

// Device control
await client.setLocation("37.4219", "-122.0840");
await client.setAirplaneMode(true);
await client.toggleAirplaneMode();
await client.setNetworkConditions({ offline: false, latency: 200, downloadSpeed: 5000 });
await client.openNotifications();
await client.setDarkMode(true);
await client.setOrientation("LANDSCAPE");

// Browser (web platform)
await client.openBrowser("https://example.com");
await client.switchTab({ index: 1 });
await client.closeTab();
await client.getConsoleLogs("logs");
await client.clearConsoleLogs();
await client.assertNoJSErrors();
await client.mockNetwork({
  url: "https://api.example.com/user",
  method: "GET",
  response: { status: 200, body: '{"id":1}' },
});
```

> The REST server still rejects `runScript`, `evalScript`, `assertScreenshot`,
> `assertWithAI` and `runWebViewScript` with HTTP 400, so these five methods throw
> `MaestroError`. These step types run only in YAML flows, except `assertWithAI`:
> no driver runs AI steps, so it fails in YAML flows too.

Not every server step type has a typed method — but `executeStep({ type: "...", ... })`
forwards any raw step dict to the server, which supports ~90 step types in total.

## Full API reference

See the client [`README.md`](../../client/typescript/README.md) for the complete
`MaestroClient` method table.
