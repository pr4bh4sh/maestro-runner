package core

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/devicelab-dev/maestro-runner/pkg/flow"
)

// The place Contacts draws its create button at first, and where it ends up.
var firstPlace, finalPlace = Bounds{870, 2211, 147, 147}, Bounds{870, 1938, 147, 147}

func TestLaunchTapFind(t *testing.T) {
	const ms = time.Millisecond
	errGone := errors.New("not found")
	at := func(b Bounds) (*ElementInfo, error) { return &ElementInfo{Bounds: b}, nil }

	for name, tc := range map[string]struct {
		readTime time.Duration
		// target answers a lookup by the time since the first one began.
		target           func(since time.Duration) (*ElementInfo, error)
		want             Bounds
		wantErr          error
		atLeast, atMost  time.Duration
		readsLongTimeout bool // the last lookup was a fresh one with the step's timeout
	}{
		"already still": {
			target: func(time.Duration) (*ElementInfo, error) { return at(finalPlace) },
			want:   finalPlace, atLeast: time.Second, atMost: 1100 * ms,
		},
		"moves, then stays": {
			target: func(since time.Duration) (*ElementInfo, error) {
				if since < 800*ms {
					return at(firstPlace)
				}
				return at(finalPlace)
			},
			want: finalPlace, atLeast: 1800 * ms, atMost: 1950 * ms,
		},
		// Two slow reads of the first place span more than a second from when
		// they returned, but not from what they saw.
		"slow reads do not count as still": {
			readTime: 700 * ms,
			target: func(since time.Duration) (*ElementInfo, error) {
				if since < 800*ms {
					return at(firstPlace)
				}
				return at(finalPlace)
			},
			want: finalPlace, atLeast: 1800 * ms, atMost: 3800 * ms,
		},
		"never settles": {
			target: func(since time.Duration) (*ElementInfo, error) {
				return at(Bounds{int(since / (100 * ms)), 0, 10, 10})
			},
			want: Bounds{29, 0, 10, 10}, atLeast: 2900 * ms, atMost: 3100 * ms,
		},
		"vanishes and comes back elsewhere": {
			target: func(since time.Duration) (*ElementInfo, error) {
				switch {
				case since < 200*ms:
					return at(firstPlace)
				case since < 600*ms:
					return nil, errGone
				}
				return at(finalPlace)
			},
			want: finalPlace, atLeast: 1600 * ms, atMost: 1750 * ms,
		},
		// Not tapped at the place it left.
		"vanishes for good": {
			target: func(since time.Duration) (*ElementInfo, error) {
				if since < 200*ms {
					return at(firstPlace)
				}
				return nil, errGone
			},
			wantErr: errGone, atLeast: 3 * time.Second, atMost: 3100 * ms, readsLongTimeout: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var l LaunchTap
				l.Note(&flow.LaunchAppStep{}, true)
				start, lastTimeout := time.Now(), 0
				got, err := l.Find(context.Background(), 17000, func(timeoutMs int) (*ElementInfo, error) {
					lastTimeout = timeoutMs
					since := time.Since(start)
					time.Sleep(tc.readTime)
					return tc.target(since)
				})
				if !errors.Is(err, tc.wantErr) || (err == nil && got.Bounds != tc.want) {
					t.Fatalf("got %+v, %v; want %+v, %v", got, err, tc.want, tc.wantErr)
				}
				if took := time.Since(start); took < tc.atLeast || took > tc.atMost {
					t.Errorf("took %v, want %v to %v", took, tc.atLeast, tc.atMost)
				}
				if tc.readsLongTimeout != (lastTimeout == 17000) {
					t.Errorf("last lookup had %dms", lastTimeout)
				}
			})
		})
	}
}

func TestLaunchTapFind_StopsWithTheFlow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var l LaunchTap
		l.Note(&flow.LaunchAppStep{}, true)
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		_, err := l.Find(ctx, 0, func(int) (*ElementInfo, error) { return &ElementInfo{Bounds: finalPlace}, nil })
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want the flow's own deadline", err)
		}
	})
}

// Only the first tap after a launch waits.
func TestLaunchTapPending(t *testing.T) {
	var l LaunchTap
	for i, s := range []struct {
		step flow.Step
		ok   bool
		want bool
	}{
		{&flow.TapOnStep{}, true, false},
		{&flow.LaunchAppStep{}, false, false},
		{&flow.LaunchAppStep{}, true, true},
		{&flow.WaitForAnimationToEndStep{}, true, true},
		{&flow.TapOnStep{}, false, true}, // an optional tap that found nothing
		{&flow.TapOnStep{}, true, false},
		{&flow.LaunchAppStep{}, true, true},
		{&flow.TapOnPointStep{}, true, false},
	} {
		if l.Note(s.step, s.ok); l.Pending() != s.want {
			t.Errorf("after step %d (%T, ok=%v): pending = %v, want %v", i, s.step, s.ok, l.Pending(), s.want)
		}
	}
}
