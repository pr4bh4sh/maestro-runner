package uiautomator2

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/devicelab-dev/maestro-runner/pkg/core"
	"github.com/devicelab-dev/maestro-runner/pkg/flow"
)

// The button is drawn 273px too low for the first 300ms it is seen. The first
// tap after launchApp must go out once, after it settled; the next one at once.
func TestFirstTapAfterLaunch_GoesWhereTheTargetSettles(t *testing.T) {
	button := flow.Selector{ID: "fab"}
	for name, step := range map[string]flow.Step{
		"tapOn":              &flow.TapOnStep{Selector: button},
		"tapOn with a point": &flow.TapOnStep{Selector: button, Point: "50%,50%"},
		"doubleTapOn":        &flow.DoubleTapOnStep{Selector: button},
		"longPressOn":        &flow.LongPressOnStep{Selector: button},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var mu sync.Mutex
			var seen time.Time
			var tapped []int
			place := func() int {
				if seen.IsZero() {
					seen = time.Now()
				}
				if time.Since(seen) < 300*time.Millisecond {
					return 2211
				}
				return 1938
			}
			reply := func(value func() interface{}) func(http.ResponseWriter, *http.Request) {
				return func(w http.ResponseWriter, _ *http.Request) {
					mu.Lock()
					defer mu.Unlock()
					writeJSON(w, map[string]interface{}{"value": value()})
				}
			}
			tap := reply(func() interface{} { tapped = append(tapped, place()); return nil })
			server := setupMockServer(t, map[string]func(http.ResponseWriter, *http.Request){
				"POST /appium/device/launch_app": reply(func() interface{} { return nil }),
				"POST /element":                  reply(func() interface{} { return map[string]string{"ELEMENT": "e"} }),
				"GET /element/e/text":            reply(func() interface{} { return "" }),
				"GET /element/e/rect": reply(func() interface{} {
					return map[string]int{"x": 870, "y": place(), "width": 147, "height": 147}
				}),
				"POST /element/e/click":              tap,
				"POST /appium/gestures/click":        tap,
				"POST /appium/gestures/double_click": tap,
				"POST /appium/gestures/long_click":   tap,
			})
			defer server.Close()
			d := New(newMockHTTPClient(server.URL).Client, &core.PlatformInfo{ScreenWidth: 1080, ScreenHeight: 2400}, &MockShellExecutor{})

			if res := d.Execute(&flow.LaunchAppStep{AppID: "com.test.app"}); !res.Success {
				t.Fatalf("launchApp: %v", res.Error)
			}
			if res := d.Execute(step); !res.Success {
				t.Fatalf("first tap: %v", res.Error)
			}
			if len(tapped) != 1 || tapped[0] != 1938 {
				t.Errorf("tapped at y=%v, want one tap at the final place, 1938", tapped)
			}
			if held := time.Since(seen); held < 1300*time.Millisecond {
				t.Errorf("tapped %v after the button showed, want it still for 1s first", held)
			}
			again := time.Now()
			if res := d.Execute(step); !res.Success || time.Since(again) > 800*time.Millisecond {
				t.Errorf("second tap: success=%v after %v, want no wait", res.Success, time.Since(again))
			}
		})
	}
}
