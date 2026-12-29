package cli

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/devicelab-dev/maestro-runner/pkg/core"
	"github.com/devicelab-dev/maestro-runner/pkg/logger"
	"github.com/devicelab-dev/maestro-runner/pkg/server"
	"github.com/urfave/cli/v2"
)

var serverCommand = &cli.Command{
	Name:  "server",
	Usage: "Start the REST API server for remote test execution",
	Description: `Start an HTTP server that exposes session-based endpoints for
executing Maestro steps via JSON instead of YAML flow files.

Examples:
  maestro-runner server
  maestro-runner server --port 9999
  maestro-runner server --host 0.0.0.0   # accept other machines (no auth)
  maestro-runner --platform android server`,
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:    "host",
			Usage:   "Address to listen on; use 0.0.0.0 to accept connections from other machines (no authentication)",
			Value:   "127.0.0.1",
			EnvVars: []string{"MAESTRO_SERVER_HOST"},
		},
		&cli.IntFlag{
			Name:    "port",
			Usage:   "Port to listen on",
			Value:   9999,
			EnvVars: []string{"MAESTRO_SERVER_PORT"},
		},
		waitForIdleTimeoutFlag(),
		&cli.BoolFlag{
			Name:  "headed",
			Usage: "Show the browser window for web sessions (default is headless)",
		},
		&cli.StringFlag{
			Name:    "browser",
			Usage:   "Browser for web sessions: chrome, chromium, or path to binary",
			EnvVars: []string{"MAESTRO_BROWSER"},
		},
		&cli.StringFlag{
			Name:    "window-size",
			Aliases: []string{"screen-size"},
			Usage:   "Browser viewport for web sessions as WxH, e.g. 390x844 (default 1280x800)",
			EnvVars: []string{"MAESTRO_WINDOW_SIZE"},
		},
		&cli.StringFlag{
			Name:    "user-data-dir",
			Usage:   "Chrome user-data-dir for a persistent profile across web sessions",
			EnvVars: []string{"MAESTRO_USER_DATA_DIR"},
		},
	},
	Action: runServer,
}

// resolveDriver picks the driver for a session: an explicit driver on the
// request wins, then --driver from the command line, then "" so the platform
// default applies. The --driver fallback is what the E2E matrix relies on --
// without it the flag was silently dropped and every session fell back to the
// platform default (devicelab on Android), so `--driver uiautomator2 server`
// quietly ran a devicelab driver.
func resolveDriver(requestDriver, flagDriver string) string {
	if requestDriver != "" {
		return requestDriver
	}
	return flagDriver
}

// newSessionDriverFactory returns the function that opens the driver for a
// POST /session. The request picks the platform, device, app and driver; the
// command line gives the rest, for every session.
func newSessionDriverFactory(c *cli.Context, create func(*RunConfig) (core.Driver, func(), error)) func(server.SessionRequest) (core.Driver, func(), error) {
	// The context that holds name: a flag given before `server` is on the parent.
	flagContext := func(name string) *cli.Context {
		if parent := c.Lineage()[1]; !c.IsSet(name) && parent != nil && parent.IsSet(name) {
			return parent
		}
		return c
	}
	getString := func(name string) string { return flagContext(name).String(name) }

	return func(req server.SessionRequest) (core.Driver, func(), error) {
		cfg := &RunConfig{
			Platform:           strings.ToLower(req.PlatformName),
			Driver:             resolveDriver(req.Driver, getString("driver")),
			AppID:              req.AppID,
			AppFile:            getString("app-file"),
			AppiumURL:          getString("appium-url"),
			CapsFile:           getString("caps"),
			TeamID:             getString("team-id"),
			WaitForIdleTimeout: flagContext("wait-for-idle-timeout").Int("wait-for-idle-timeout"),
			Headed:             flagContext("headed").Bool("headed"),
			Browser:            getString("browser"),
			WindowSize:         getString("window-size"),
			UserDataDir:        getString("user-data-dir"),
		}
		if req.DeviceID != "" {
			cfg.Devices = []string{req.DeviceID}
		}
		// Loaded per session: createAppiumDriver writes into the map.
		if cfg.CapsFile != "" {
			caps, err := loadCapabilities(cfg.CapsFile)
			if err != nil {
				return nil, nil, err
			}
			cfg.Capabilities = caps
		}

		// CreateWebDriver expands ${...} with the runner's environment. From a
		// request, that would send the environment to a URL the client chose.
		if cfg.Platform == "web" && strings.Contains(cfg.AppID, "${") {
			return nil, nil, fmt.Errorf("%w: appId must be a plain URL: ${...} is not expanded in server sessions", server.ErrInvalidRequest)
		}

		driver, cleanup, err := create(cfg)
		if err != nil {
			return nil, nil, err
		}
		// As the flow runner does: some drivers act on 0 only through this call.
		if err := driver.SetWaitForIdleTimeout(cfg.WaitForIdleTimeout); err != nil {
			logger.Warn("set wait-for-idle timeout: %v", err)
		}
		return driver, cleanup, nil
	}
}

func runServer(c *cli.Context) error {
	port := c.Int("port")

	// Initialize logging
	if err := logger.Init("maestro-server.log"); err != nil {
		fmt.Printf("Warning: Failed to initialize logger: %v\n", err)
	}
	defer logger.Close()

	srv := server.New(newSessionDriverFactory(c, CreateDriver))

	// Create HTTP server
	host := c.String("host")
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	httpServer := &http.Server{
		Addr:    addr,
		Handler: srv.Handler(),
	}

	// Graceful shutdown on SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		fmt.Println("\nShutting down server...")
		srv.ShutdownAll()
		if err := httpServer.Shutdown(context.Background()); err != nil {
			logger.Error("Server shutdown error: %v", err)
		}
	}()

	fmt.Printf("maestro-runner server listening on %s\n", addr)
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		fmt.Printf("WARNING: %s is reachable from other machines and has no authentication\n", addr)
	}
	fmt.Printf("  POST   /session              - Create a new session\n")
	fmt.Printf("  POST   /session/{id}/execute  - Execute a step\n")
	fmt.Printf("  GET    /session/{id}/screenshot - Take screenshot\n")
	fmt.Printf("  GET    /session/{id}/source    - Get view hierarchy\n")
	fmt.Printf("  GET    /session/{id}/device-info - Get device info\n")
	fmt.Printf("  DELETE /session/{id}           - Delete session\n")
	fmt.Printf("  GET    /status                 - Server status\n")
	fmt.Println()

	if err := httpServer.ListenAndServe(); err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}
