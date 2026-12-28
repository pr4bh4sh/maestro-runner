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

func runServer(c *cli.Context) error {
	// Helper to get flag value from current or parent context
	getString := func(name string) string {
		if c.IsSet(name) {
			return c.String(name)
		}
		if c.Lineage()[1] != nil {
			return c.Lineage()[1].String(name)
		}
		return c.String(name)
	}
	getBool := func(name string) bool {
		if c.IsSet(name) {
			return c.Bool(name)
		}
		if c.Lineage()[1] != nil {
			return c.Lineage()[1].Bool(name)
		}
		return c.Bool(name)
	}

	port := c.Int("port")
	verbose := getBool("verbose")
	_ = verbose

	// Initialize logging
	if err := logger.Init("maestro-server.log"); err != nil {
		fmt.Printf("Warning: Failed to initialize logger: %v\n", err)
	}
	defer logger.Close()

	// Create server with driver factory
	srv := server.New(func(req server.SessionRequest) (core.Driver, func(), error) {
		platform := strings.ToLower(req.PlatformName)

		// The per-request driver wins; --driver on the command line is the
		// fallback. Without the fallback the flag was silently ignored and every
		// session fell back to the platform default (devicelab on Android), so
		// `--driver uiautomator2 server` started a devicelab driver anyway.
		cfg := &RunConfig{
			Platform: platform,
			Driver:   resolveDriver(req.Driver, getString("driver")),
			AppID:    req.AppID,
		}
		if req.DeviceID != "" {
			cfg.Devices = []string{req.DeviceID}
		}

		// Inherit global flags
		cfg.AppFile = getString("app-file")
		cfg.AppiumURL = getString("appium-url")
		cfg.CapsFile = getString("caps")
		cfg.TeamID = getString("team-id")

		switch platform {
		case "android":
			return CreateAndroidDriver(cfg)
		case "ios":
			return CreateIOSDriver(cfg)
		default:
			return nil, nil, fmt.Errorf("unsupported platform: %s", req.PlatformName)
		}
	})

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
