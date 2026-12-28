package devicelab

import (
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/devicelab-dev/maestro-runner/pkg/core"
	"github.com/devicelab-dev/maestro-runner/pkg/flow"
	"github.com/devicelab-dev/maestro-runner/pkg/uiautomator2"
)

// movingClient shows its button 400ms after start, 273px too low until 700ms
// later. Every tap is recorded by where it went.
type movingClient struct {
	*appLifecycleClient
	start    time.Time
	findErr  error // what FindFirstOf answers instead
	finds    int
	tapped   []int // y
	treeRead int
}

func (c *movingClient) button() (*uiautomator2.Element, error) {
	time.Sleep(20 * time.Millisecond) // a lookup takes time, and moves the fake clock
	switch since := time.Since(c.start); {
	case since < 400*time.Millisecond:
		return nil, errors.New("element not found")
	case since < 1100*time.Millisecond:
		return uiautomator2.NewCachedElement("e", "", uiautomator2.ElementRect{X: 870, Y: 2211, Width: 147, Height: 147}), nil
	}
	return uiautomator2.NewCachedElement("e", "", uiautomator2.ElementRect{X: 870, Y: 1938, Width: 147, Height: 147}), nil
}

func (c *movingClient) FindElement(string, string) (*uiautomator2.Element, error) { return c.button() }
func (c *movingClient) FindFirstOf([]string) (*uiautomator2.Element, error) {
	c.finds++
	if c.findErr != nil {
		return nil, c.findErr
	}
	return c.button()
}
func (c *movingClient) FindFirstAndClickChecked([]string, int, int, bool) (*uiautomator2.Element, bool, string, int, error) {
	elem, err := c.button()
	if err != nil {
		return nil, false, "", -1, err
	}
	rect, _ := elem.Rect()
	c.tapped = append(c.tapped, rect.Y)
	return elem, true, "", 0, nil
}
func (c *movingClient) record(y int) error          { c.tapped = append(c.tapped, y-147/2); return nil }
func (c *movingClient) Click(_, y int) error        { return c.record(y) }
func (c *movingClient) DoubleClick(_, y int) error  { return c.record(y) }
func (c *movingClient) LongClick(_, y, _ int) error { return c.record(y) }
func (c *movingClient) TreeHash() (uint64, error)   { c.treeRead++; return uint64(c.treeRead), nil }

func launchedDriver(t *testing.T, findErr error) (*Driver, *movingClient) {
	t.Helper()
	c := &movingClient{appLifecycleClient: &appLifecycleClient{scriptedClient: &scriptedClient{trackingClient: newTrackingClient()}}, findErr: findErr}
	d := New(c, &core.PlatformInfo{ScreenWidth: 1080, ScreenHeight: 2400}, &mockShell{})
	if res := d.Execute(&flow.LaunchAppStep{AppID: "com.test.app"}); !res.Success {
		t.Fatalf("launchApp: %v", res.Error)
	}
	c.start = time.Now()
	return d, c
}

func TestFirstTapAfterLaunch_GoesWhereTheTargetSettles(t *testing.T) {
	button := flow.Selector{ID: "fab"}
	for name, step := range map[string]flow.Step{
		"tapOn":                &flow.TapOnStep{Selector: button},
		"tapOn with a point":   &flow.TapOnStep{Selector: button, Point: "50%,50%"},
		"tapOn, short timeout": &flow.TapOnStep{Selector: button, BaseStep: flow.BaseStep{TimeoutMs: 600}},
		"doubleTapOn":          &flow.DoubleTapOnStep{Selector: button},
		"longPressOn":          &flow.LongPressOnStep{Selector: button},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				d, c := launchedDriver(t, nil)
				if res := d.Execute(step); !res.Success {
					t.Fatalf("%v", res.Error)
				}
				if fmt.Sprint(c.tapped) != "[1938]" {
					t.Errorf("tapped at y=%v, want one tap at the final place, 1938", c.tapped)
				}
				if took := time.Since(c.start); took < 2100*time.Millisecond || took > 2800*time.Millisecond {
					t.Errorf("took %v, want about 1s after the button settled at 1.1s", took)
				}

				again, finds := time.Now(), c.finds
				if res := d.Execute(step); !res.Success {
					t.Fatalf("second tap: %v", res.Error)
				}
				if took := time.Since(again); took > 500*time.Millisecond || c.finds != finds || len(c.tapped) != 2 {
					t.Errorf("second tap took %v with %d extra looks, taps %v; want no wait", took, c.finds-finds, c.tapped)
				}
			})
		})
	}
}

// An agent that cannot answer the look still gets the tap.
func TestFirstTapAfterLaunch_AgentWithoutFindFirstOf(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, c := launchedDriver(t, errors.New("unknown_method: Unknown method: UI.findFirstOf"))
		if res := d.Execute(&flow.TapOnStep{Selector: flow.Selector{ID: "fab"}}); !res.Success || len(c.tapped) != 1 {
			t.Errorf("success=%v taps %v, want one tap", res.Success, c.tapped)
		}
	})
}

// A point has no target to watch: it is tapped at once and ends the wait.
func TestFirstTapAfterLaunch_PointDoesNotWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, c := launchedDriver(t, nil)
		if res := d.Execute(&flow.TapOnPointStep{X: 10, Y: 20}); !res.Success || c.finds != 0 || time.Since(c.start) > 400*time.Millisecond {
			t.Errorf("success=%v, %d looks, took %v; want an immediate tap", res.Success, c.finds, time.Since(c.start))
		}
		if d.launchTap.Pending() {
			t.Error("the tap after it would still wait")
		}
	})
}
