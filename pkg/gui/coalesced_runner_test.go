package gui

import (
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCoalescedRunnerCollapsesTriggersWhileRunning(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var runs, active atomic.Int32
	var overlapped atomic.Bool

	runner := newCoalescedRunner(func() {
		if active.Add(1) > 1 {
			overlapped.Store(true)
		}
		runs.Add(1)
		started <- struct{}{}
		<-release
		active.Add(-1)
	})

	runner.Trigger()
	<-started

	// A burst of events while the first run is stuck on a slow call.
	for i := 0; i < 100; i++ {
		runner.Trigger()
	}

	release <- struct{}{}
	// The burst collapses into exactly one rerun.
	<-started
	release <- struct{}{}

	assert.Equal(t, int32(2), runs.Load())
	assert.False(t, overlapped.Load())
}

func TestCoalescedRunnerRunsAgainAfterGoingIdle(t *testing.T) {
	done := make(chan struct{})
	var runs atomic.Int32

	runner := newCoalescedRunner(func() {
		runs.Add(1)
		done <- struct{}{}
	})

	runner.Trigger()
	<-done

	// Whether or not the first loop has exited yet, this trigger must not be lost.
	runner.Trigger()
	<-done

	assert.Equal(t, int32(2), runs.Load())
}
