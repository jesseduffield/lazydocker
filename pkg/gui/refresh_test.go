package gui

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestRefreshCoalescerCoalescesConcurrentTriggers(t *testing.T) {
	var coalescer refreshCoalescer
	var runs atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	secondRun := make(chan struct{})

	refresh := func() {
		n := runs.Add(1)
		if n == 1 {
			close(started)
			<-release
		}
		if n == 2 {
			close(secondRun)
		}
	}

	coalescer.trigger(refresh)
	<-started

	for i := 0; i < 10; i++ {
		coalescer.trigger(refresh)
	}
	close(release)

	select {
	case <-secondRun:
	case <-time.After(time.Second):
		t.Fatal("expected a coalesced follow-up refresh")
	}
	time.Sleep(50 * time.Millisecond)
	if got := runs.Load(); got != 2 {
		t.Fatalf("expected 2 runs (initial + one coalesced follow-up), got %d", got)
	}
}
