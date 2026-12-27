package executor

import (
	"testing"

	"github.com/devicelab-dev/maestro-runner/pkg/flow"
)

// A sleep inside a runFlow is handled by the runner; the driver (nil here)
// must never see it.
func TestRunNestedStep_SleepDoesNotReachDriver(t *testing.T) {
	fr := &FlowRunner{}
	if res := fr.runNestedStep(&flow.SleepStep{DurationMs: 1}); !res.Success {
		t.Fatalf("nested sleep failed: %+v", res)
	}
}
