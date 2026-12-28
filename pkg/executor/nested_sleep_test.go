package executor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/devicelab-dev/maestro-runner/pkg/core"
	"github.com/devicelab-dev/maestro-runner/pkg/flow"
)

// A sleep inside a runFlow is handled by the runner; the driver (nil here)
// must never see it.
func TestRunNestedStep_SleepDoesNotReachDriver(t *testing.T) {
	fr := &FlowRunner{ctx: context.Background()}
	if res := fr.runNestedStep(&flow.SleepStep{DurationMs: 1}); !res.Success {
		t.Fatalf("nested sleep failed: %+v", res)
	}
}

// A sleep ends when its run is cancelled, at the top level and nested, and
// still takes its full time, or none for zero and negative, when it is not.
func TestSleepStopsWhenCancelled(t *testing.T) {
	for name, run := range map[string]func(*FlowRunner, flow.Step) *core.CommandResult{
		"top level": func(fr *FlowRunner, s flow.Step) *core.CommandResult { return fr.runStep(0, s, nil) },
		"nested":    func(fr *FlowRunner, s flow.Step) *core.CommandResult { return fr.runNestedStep(s) },
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
			defer cancel()
			start := time.Now()
			res := run(&FlowRunner{ctx: ctx}, &flow.SleepStep{DurationMs: 3000})
			if took := time.Since(start); took > time.Second {
				t.Errorf("cancelled sleep took %v", took)
			}
			if res.Success || !errors.Is(res.Error, context.DeadlineExceeded) {
				t.Errorf("cancelled sleep: success %v, error %v", res.Success, res.Error)
			}

			for ms, atLeast := range map[int]time.Duration{60: 55 * time.Millisecond, 0: 0, -5: 0} {
				start := time.Now()
				res := run(&FlowRunner{ctx: context.Background()}, &flow.SleepStep{DurationMs: ms})
				if took := time.Since(start); !res.Success || took < atLeast {
					t.Errorf("sleep %d: success %v after %v", ms, res.Success, took)
				}
			}
		})
	}
}
