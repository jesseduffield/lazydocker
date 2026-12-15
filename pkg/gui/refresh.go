package gui

import "sync/atomic"

// refreshCoalescer runs at most one refresh at a time. Triggers that arrive
// while a refresh is in flight are collapsed into a single follow-up refresh.
type refreshCoalescer struct {
	running atomic.Bool
	pending atomic.Bool
}

func (c *refreshCoalescer) trigger(refresh func()) {
	if !c.running.CompareAndSwap(false, true) {
		c.pending.Store(true)
		return
	}

	go c.run(refresh)
}

func (c *refreshCoalescer) run(refresh func()) {
	for {
		c.pending.Store(false)
		refresh()
		c.running.Store(false)

		if !c.pending.Swap(false) {
			return
		}
		if !c.running.CompareAndSwap(false, true) {
			return
		}
	}
}
