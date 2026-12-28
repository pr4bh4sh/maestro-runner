package devicelab

import (
	"context"
	"testing"
	"time"

	"github.com/go-rod/rod"
	rodcdp "github.com/go-rod/rod/lib/cdp"
)

// silentCDP is the DevTools connection of a WebView that stopped answering:
// the socket stays open and no call gets a reply.
type silentCDP struct{}

func (silentCDP) Event() <-chan *rodcdp.Event { return nil }

func (silentCDP) Call(ctx context.Context, _, _ string, _ any) ([]byte, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// Closing the connection to a WebView that stopped answering must not wait
// for it: cleanup holds the manager's lock, so the step hung, and so did the
// session's close after it (#66).
func TestWebViewClose_SilentWebViewDoesNotHang(t *testing.T) {
	for name, closeIt := range map[string]func(*webViewManager){
		"cleanup":         (*webViewManager).cleanup,
		"disconnect":      (*webViewManager).disconnect,
		"closeOpenedTabs": (*webViewManager).closeOpenedTabs,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := &webViewManager{
				browser:     rod.New().Client(silentCDP{}),
				evalBrowser: rod.New().Client(silentCDP{}),
				page:        &rod.Page{},
			}
			done := make(chan struct{})
			go func() {
				closeIt(m)
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(15 * time.Second):
				t.Fatal("still waiting for the silent WebView")
			}
			if m.isConnected() || m.browser != nil || m.evalBrowser != nil {
				t.Error("the dead connection was kept")
			}
		})
	}
}
