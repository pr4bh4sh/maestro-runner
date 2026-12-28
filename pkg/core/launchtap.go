package core

import (
	"context"
	"time"

	"github.com/devicelab-dev/maestro-runner/pkg/flow"
	"github.com/devicelab-dev/maestro-runner/pkg/logger"
)

// An app that has just been launched can still be laying out its first screen:
// Contacts draws its create button 273px too low until its bottom bar appears,
// up to 1s later on a slow machine. A tap aimed at the first place found lands
// where the button no longer is, and the step passes. waitForAnimationToEnd
// does not help: it is satisfied by two equal screenshots, even of a splash
// screen.
const (
	// launchStillWindow is how long the target must keep its place.
	launchStillWindow = time.Second
	// launchStillLimit stops the wait for a target that keeps moving.
	launchStillLimit = 3 * time.Second
	// launchStillGap spaces the reads.
	launchStillGap = 50 * time.Millisecond
)

// LaunchTap makes the first tap after a launchApp wait until its target stays
// at one place. The drivers that tap by position share it. The zero value is
// ready to use.
type LaunchTap struct {
	pending bool
}

// Note records a finished step: a launchApp that worked makes the next tap
// wait, and a tap that worked ends that. Other steps change nothing, so a
// waitForAnimationToEnd or an optional tap that finds nothing in between keeps
// the wait.
func (l *LaunchTap) Note(step flow.Step, ok bool) {
	if !ok {
		return
	}
	switch step.(type) {
	case *flow.LaunchAppStep:
		l.pending = true
	case *flow.TapOnStep, *flow.DoubleTapOnStep, *flow.LongPressOnStep, *flow.TapOnPointStep:
		l.pending = false
	}
}

// Pending reports whether the next tap is the first one after a launch.
func (l *LaunchTap) Pending() bool { return l.pending }

// Find returns what find found within timeoutMs. For the first tap after a
// launch it then looks the target up again until its bounds have not changed
// for launchStillWindow, for launchStillLimit at most, and returns the latest.
// A target that is gone when the limit is reached is looked up afresh, so that
// no tap goes to the place it left.
func (l *LaunchTap) Find(ctx context.Context, timeoutMs int, find func(timeoutMs int) (*ElementInfo, error)) (*ElementInfo, error) {
	info, err := find(timeoutMs)
	if err != nil || info == nil || !l.pending {
		return info, err
	}
	start := time.Now()
	// The place counts as held from the end of the first read that returned it
	// to the start of the latest one: a read can take longer than a move, and
	// its bounds are from some moment within it.
	heldFrom, gone := start, false
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(launchStillGap):
		}
		readStart := time.Now()
		left := launchStillLimit - readStart.Sub(start)
		if left <= 0 {
			break
		}
		next, err := find(max(1, int(left.Milliseconds())))
		if err != nil || next == nil {
			gone = true
			continue
		}
		if gone || next.Bounds != info.Bounds {
			logger.Debug("first tap after launch: target moved from %+v to %+v", info.Bounds, next.Bounds)
			info, heldFrom, gone = next, time.Now(), false
			continue
		}
		info = next
		if readStart.Sub(heldFrom) >= launchStillWindow {
			return info, nil
		}
	}
	if gone {
		logger.Info("first tap after launch: target gone after %v, looking it up again", launchStillLimit)
		return find(timeoutMs)
	}
	logger.Info("first tap after launch: target not still after %v, tapping it at %+v", launchStillLimit, info.Bounds)
	return info, nil
}
