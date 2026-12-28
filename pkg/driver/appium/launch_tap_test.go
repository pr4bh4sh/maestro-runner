package appium

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/devicelab-dev/maestro-runner/pkg/flow"
)

// The button is drawn 273px too low for the first 300ms it is seen. The first
// tap after launchApp must go out once, to the final place; the next at once.
// iOS is left as it was.
func TestFirstTapAfterLaunch_GoesWhereTheTargetSettles(t *testing.T) {
	button := flow.Selector{ID: "fab"}
	pointerY := regexp.MustCompile(`"y":(\d+)`)
	for name, tc := range map[string]struct {
		step     flow.Step
		platform string
		wantY    string
	}{
		"tapOn":       {&flow.TapOnStep{Selector: button}, "android", "2011"},
		"doubleTapOn": {&flow.DoubleTapOnStep{Selector: button}, "android", "2011"},
		"longPressOn": {&flow.LongPressOnStep{Selector: button}, "android", "2011"},
		"iOS":         {&flow.DoubleTapOnStep{Selector: button}, "ios", "2284"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var mu sync.Mutex
			var seen time.Time
			var tapped []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				var value interface{}
				switch p := r.URL.Path; {
				case strings.HasSuffix(p, "/element"):
					value = map[string]string{"ELEMENT": "e"}
				case strings.HasSuffix(p, "/rect"):
					if seen.IsZero() {
						seen = time.Now()
					}
					y := 2211
					if time.Since(seen) >= 300*time.Millisecond {
						y = 1938
					}
					value = map[string]int{"x": 870, "y": y, "width": 147, "height": 147}
				case strings.HasSuffix(p, "/displayed"):
					value = true
				case strings.HasSuffix(p, "/text"):
					value = ""
				case strings.HasSuffix(p, "/actions") && r.Method == http.MethodPost:
					body, _ := io.ReadAll(r.Body)
					if m := pointerY.FindSubmatch(body); m != nil {
						tapped = append(tapped, string(m[1]))
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"value": value})
			}))
			defer server.Close()
			d := createTestAppiumDriver(server)
			d.platform, d.client.platform = tc.platform, tc.platform

			if res := d.Execute(&flow.LaunchAppStep{AppID: "com.example.app"}); !res.Success {
				t.Fatalf("launchApp: %v", res.Error)
			}
			if res := d.Execute(tc.step); !res.Success {
				t.Fatalf("first tap: %v", res.Error)
			}
			if len(tapped) != 1 || tapped[0] != tc.wantY {
				t.Errorf("tapped at y=%v, want one tap at %s", tapped, tc.wantY)
			}
			again := time.Now()
			if res := d.Execute(tc.step); !res.Success || time.Since(again) > 800*time.Millisecond {
				t.Errorf("second tap: success=%v after %v, want no wait", res.Success, time.Since(again))
			}
		})
	}
}
