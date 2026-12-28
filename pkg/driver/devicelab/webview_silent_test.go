package devicelab

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/devicelab-dev/maestro-runner/pkg/core"
)

// cdpReplies are the answers go-rod reads something from; any other call is
// answered with an empty object.
var cdpReplies = map[string]string{
	"Target.getTargets":                     `{"targetInfos":[{"targetId":"1","type":"page","url":"about:blank"}]}`,
	"Target.attachToTarget":                 `{"sessionId":"s"}`,
	"Target.getTargetInfo":                  `{"targetInfo":{"targetId":"1","type":"page","url":"about:blank"}}`,
	"Page.addScriptToEvaluateOnNewDocument": `{"identifier":"1"}`,
	"Runtime.evaluate":                      `{"result":{"type":"object","objectId":"1"}}`,
	"Runtime.callFunctionOn":                `{"result":{"type":"string","value":"visible"}}`,
}

// rodHandshake answers the WebSocket upgrade as go-rod checks it: with the
// accept value of its fixed key "nil".
type rodHandshake struct{ http.ResponseWriter }

func (h rodHandshake) WriteHeader(code int) {
	sum := sha1.Sum([]byte("nil258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	h.Header().Set("Sec-WebSocket-Accept", base64.StdEncoding.EncodeToString(sum[:]))
	h.ResponseWriter.WriteHeader(code)
}

func (h rodHandshake) Unwrap() http.ResponseWriter { return h.ResponseWriter }

// serveDevTools serves a browser with one tab on a Unix socket. From the
// first silentFrom call on, a connection stays open and answers nothing.
func serveDevTools(t *testing.T, silentFrom string) (socketPath string, wentSilent *atomic.Bool) {
	t.Helper()
	dir, err := os.MkdirTemp("", "cdp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	wentSilent = new(atomic.Bool)
	sock := filepath.Join(dir, "s")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/devtools/") {
			_, _ = w.Write([]byte(`[{"id":"1","type":"page","url":"about:blank"}]`))
			return
		}
		// go-rod sends "nil" as its key, which this library refuses; see
		// rodHandshake for the answer go-rod wants.
		r.Header.Set("Sec-WebSocket-Key", "AAAAAAAAAAAAAAAAAAAAAA==")
		c, err := websocket.Accept(rodHandshake{w}, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = c.CloseNow() }()
		c.SetReadLimit(-1)
		silent := false
		for {
			_, data, err := c.Read(r.Context())
			if err != nil {
				return
			}
			var req struct {
				ID        int    `json:"id"`
				SessionID string `json:"sessionId"`
				Method    string `json:"method"`
			}
			if err := json.Unmarshal(data, &req); err != nil {
				return
			}
			if silent = silent || req.Method == silentFrom; silent {
				wentSilent.Store(true)
				continue
			}
			result := cdpReplies[req.Method]
			if result == "" {
				result = "{}"
			}
			_ = c.Write(r.Context(), websocket.MessageText,
				fmt.Appendf(nil, `{"id":%d,"sessionId":%q,"result":%s}`, req.ID, req.SessionID, result))
		}
	})}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	return sock, wentSilent
}

func shortCDPLimits(t *testing.T) {
	t.Helper()
	setup, attach := cdpSetupTimeout, cdpAttachTimeout
	cdpSetupTimeout, cdpAttachTimeout = 500*time.Millisecond, 500*time.Millisecond
	t.Cleanup(func() { cdpSetupTimeout, cdpAttachTimeout = setup, attach })
}

// returnsSoon runs f and fails the test when it is still running after 8 s.
func returnsSoon(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		f()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
		t.Fatalf("%s is still waiting", what)
	}
}

// A page that stops answering at any point of the setup must fail the
// connect: it holds the manager's lock, so every later call hung too (#66).
func TestWebViewConnect_PageGoesSilentDuringSetup(t *testing.T) {
	shortCDPLimits(t)
	for _, tc := range []struct{ cdpType, silentFrom string }{
		{"browser", "Page.enable"},
		{"browser", "Page.addScriptToEvaluateOnNewDocument"},
		{"browser", "Runtime.evaluate"},
		{"browser", "Network.enable"},
		{"webview", "Network.enable"},
	} {
		t.Run(tc.cdpType+" "+tc.silentFrom, func(t *testing.T) {
			sock, wentSilent := serveDevTools(t, tc.silentFrom)
			m := newWebViewManager(silentForwarder{path: sock})
			returnsSoon(t, "connect", func() {
				if err := m.connect(&core.CDPInfo{Socket: "s"}, tc.cdpType); err == nil {
					t.Error("connect succeeded on a silent page")
				}
			})
			if !wentSilent.Load() {
				t.Errorf("connect never got to %s", tc.silentFrom)
			}
			if m.isConnected() || m.getNetworkTracker() != nil {
				t.Error("the failed connection was kept")
			}
		})
	}
}

func TestWebViewEvalPage_SilentDevTools(t *testing.T) {
	shortCDPLimits(t)
	sock, wentSilent := serveDevTools(t, "Target.setDiscoverTargets")
	m := newWebViewManager(nil)
	m.socketPath = sock
	returnsSoon(t, "evalPage", func() {
		if _, err := m.evalPage(); err == nil {
			t.Error("evalPage succeeded on a silent DevTools end")
		}
	})
	if !wentSilent.Load() {
		t.Error("evalPage never got to Target.setDiscoverTargets")
	}
}

// The setup deadline must not cut off a connection that was set up in time,
// and closing it must close its sockets.
func TestWebViewConnect_OutlivesTheSetupDeadline(t *testing.T) {
	shortCDPLimits(t)
	for _, cdpType := range []string{"browser", "webview"} {
		t.Run(cdpType, func(t *testing.T) {
			sock, _ := serveDevTools(t, "")
			m := newWebViewManager(silentForwarder{path: sock})
			if err := m.connect(&core.CDPInfo{Socket: "s"}, cdpType); err != nil {
				t.Fatal(err)
			}
			// The eval connection asks the browser for its pages, which this
			// server answers on either kind of connection.
			evalPage, err := m.evalPage()
			if err != nil {
				t.Fatal(err)
			}
			time.Sleep(700 * time.Millisecond)
			browser := m.browser
			if _, err := browser.Timeout(5 * time.Second).Pages(); err != nil {
				t.Errorf("connection after the setup deadline: %v", err)
			}
			if _, err := evalPage.Timeout(5 * time.Second).Eval(`() => 1`); err != nil {
				t.Errorf("eval connection after the setup deadline: %v", err)
			}
			// The page that finds and scripts use must not keep the setup
			// deadline either, also once refreshPage has picked it again.
			if _, err := m.rodPage().Timeout(5 * time.Second).Eval(`() => 1`); err != nil {
				t.Errorf("page after the setup deadline: %v", err)
			}
			if cdpType == "webview" {
				if err := m.refreshPage(); err != nil {
					t.Fatalf("refreshPage: %v", err)
				}
				time.Sleep(700 * time.Millisecond)
				if _, err := m.rodPage().Timeout(5 * time.Second).Eval(`() => 1`); err != nil {
					t.Errorf("page after refreshPage and the setup deadline: %v", err)
				}
			}

			m.disconnect()
			if _, err := browser.Timeout(5 * time.Second).Pages(); err == nil {
				t.Error("the socket is still open after disconnect")
			}
			if _, err := evalPage.Timeout(5 * time.Second).Eval(`() => 1`); err == nil {
				t.Error("the eval socket is still open after disconnect")
			}
		})
	}
}
