package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/devicelab-dev/maestro-runner/pkg/core"
	"github.com/devicelab-dev/maestro-runner/pkg/server"
	"github.com/urfave/cli/v2"
)

type idleRecorder struct {
	mockDriver
	idleMs int
}

func (d *idleRecorder) SetWaitForIdleTimeout(ms int) error { d.idleMs = ms; return nil }

// openSession starts the server command with args, as the binary does with
// test's flags on the root too, and opens one session. It returns the config
// that reached the driver setup and the idle wait set on the driver.
func openSession(t *testing.T, req server.SessionRequest, args ...string) (*RunConfig, int, error) {
	t.Helper()
	var got *RunConfig
	drv := &idleRecorder{idleMs: -1}
	create := func(cfg *RunConfig) (core.Driver, func(), error) {
		got = cfg
		return drv, func() {}, nil
	}
	var sessionErr error
	app := &cli.App{
		Flags: append(append([]cli.Flag{}, GlobalFlags...), testCommand.Flags...),
		Commands: []*cli.Command{{Name: "server", Flags: serverCommand.Flags, Action: func(c *cli.Context) error {
			_, _, sessionErr = newSessionDriverFactory(c, create)(req)
			return nil
		}}},
	}
	if err := app.Run(append([]string{"maestro-runner"}, args...)); err != nil {
		t.Fatalf("run %v: %v", args, err)
	}
	return got, drv.idleMs, sessionErr
}

func TestServerSessionConfig_Web(t *testing.T) {
	cfg, _, err := openSession(t, server.SessionRequest{PlatformName: "Web", AppID: "http://localhost:3000"},
		"server", "--headed", "--browser", "chrome", "--screen-size", "390x844", "--user-data-dir", "/tmp/profile")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Platform != "web" {
		t.Errorf("Platform = %q, want web", cfg.Platform)
	}
	web := buildWebDriverConfig(cfg)
	if web.Headless || web.URL != "http://localhost:3000" || web.Browser != "chrome" ||
		web.ViewportW != 390 || web.ViewportH != 844 || web.UserDataDir != "/tmp/profile" {
		t.Errorf("browser config = %+v", web)
	}

	cfg, _, err = openSession(t, server.SessionRequest{PlatformName: "web"}, "server")
	if err != nil {
		t.Fatal(err)
	}
	if web := buildWebDriverConfig(cfg); !web.Headless || web.UserDataDir != "" {
		t.Errorf("default browser config = %+v, want headless with no profile", web)
	}
}

func TestServerSessionConfig_DriverFallback(t *testing.T) {
	for _, tt := range []struct{ request, want string }{{"", "uiautomator2"}, {"appium", "appium"}} {
		cfg, _, err := openSession(t, server.SessionRequest{PlatformName: "android", Driver: tt.request, DeviceID: "emulator-5554"},
			"--driver", "uiautomator2", "server")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Driver != tt.want {
			t.Errorf("request driver %q with --driver uiautomator2 gave %q, want %q", tt.request, cfg.Driver, tt.want)
		}
		if len(cfg.Devices) != 1 || cfg.Devices[0] != "emulator-5554" {
			t.Errorf("Devices = %v", cfg.Devices)
		}
	}
}

// Sessions got 0 (no idle wait) where `test` waits up to 200 ms.
func TestServerSessionConfig_WaitForIdleTimeout(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want int
	}{
		{[]string{"server"}, 200},
		{[]string{"server", "--wait-for-idle-timeout", "0"}, 0},
		{[]string{"--wait-for-idle-timeout", "350", "server"}, 350},
	} {
		cfg, driverIdle, err := openSession(t, server.SessionRequest{PlatformName: "android"}, tt.args...)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.WaitForIdleTimeout != tt.want || driverIdle != tt.want {
			t.Errorf("%v: config %d, driver %d, want %d", tt.args, cfg.WaitForIdleTimeout, driverIdle, tt.want)
		}
	}
}

// Expanding ${...} from a request would send the server's environment to a
// URL that the client chose.
func TestServerSession_RefusesExpressionInWebURL(t *testing.T) {
	cfg, _, err := openSession(t, server.SessionRequest{PlatformName: "web", AppID: "http://example.test/?k=${HOME}"}, "server")
	if !errors.Is(err, server.ErrInvalidRequest) || !strings.Contains(err.Error(), "${") {
		t.Errorf("err = %v, want a refusal of ${...}", err)
	}
	if cfg != nil {
		t.Error("a driver was set up for a refused session")
	}
}

// A real server given a stand-in browser: POST /session must launch it.
func TestServerCommand_WebSessionLaunchesTheBrowser(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	browser := filepath.Join(dir, "browser")
	script := fmt.Sprintf("#!/bin/sh\necho \"$@\" > '%s'\nexit 1\n", argsFile)
	if err := os.WriteFile(browser, []byte(script), 0o755); err != nil { //#nosec G306 -- must be executable
		t.Fatal(err)
	}
	profile := filepath.Join(dir, "profile")
	port := freePort(t)
	startTestServer(t, port, "server", "--port", fmt.Sprint(port), "--browser", browser, "--user-data-dir", profile)

	post := func(body string) (int, string) {
		t.Helper()
		resp, err := http.Post(fmt.Sprintf("http://127.0.0.1:%d/session", port), "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		var e server.ErrorResponse
		if err := json.Unmarshal(raw, &e); err != nil {
			t.Fatalf("response %q: %v", raw, err)
		}
		return resp.StatusCode, e.Error
	}

	code, msg := post(`{"platformName":"web"}`)
	if code != http.StatusInternalServerError || !strings.Contains(msg, "launch browser") {
		t.Errorf("web session = %d %q, want 500 from the browser launch", code, msg)
	}
	args, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("the browser was not started: %v", err)
	}
	for _, want := range []string{"--headless", "--user-data-dir=" + profile} {
		if !strings.Contains(string(args), want) {
			t.Errorf("browser started with %q, want %q in it", args, want)
		}
	}

	if code, msg := post(`{"platformName":"linux"}`); code != http.StatusInternalServerError || !strings.Contains(msg, "unsupported platform") {
		t.Errorf("linux session = %d %q, want an unsupported platform error", code, msg)
	}
}

// --caps / APPIUM_CAPS reached `test` but not server sessions.
func TestServerSessionConfig_CapsFile(t *testing.T) {
	caps := filepath.Join(t.TempDir(), "caps.json")
	if err := os.WriteFile(caps, []byte(`{"appium:uiautomator2ServerLaunchTimeout":120000}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := openSession(t, server.SessionRequest{PlatformName: "android", Driver: "appium"}, "--caps", caps, "server")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Capabilities["appium:uiautomator2ServerLaunchTimeout"] != float64(120000) {
		t.Errorf("Capabilities = %v, want the caps file's", cfg.Capabilities)
	}
}
