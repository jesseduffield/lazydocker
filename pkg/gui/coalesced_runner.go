package gui

import "sync"

// coalescedRunner runs fn at most once at a time. Triggers that arrive while
// fn is running collapse into a single rerun once it finishes, so a burst of
// docker events can't stack up requests behind a slow call (on Docker 29 with
// the containerd image store, listing images can take tens of seconds).
type coalescedRunner struct {
	fn func()

	mu      sync.Mutex
	running bool
	pending bool
}

func newCoalescedRunner(fn func()) *coalescedRunner {
	return &coalescedRunner{fn: fn}
}

// Trigger runs fn in the background, or schedules one more run if it is
// already running. It never blocks.
func (r *coalescedRunner) Trigger() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.running {
		r.pending = true
		return
	}
	r.running = true
	go r.loop()
}

func (r *coalescedRunner) loop() {
	for {
		r.fn()

		r.mu.Lock()
		if !r.pending {
			r.running = false
			r.mu.Unlock()
			return
		}
		r.pending = false
		r.mu.Unlock()
	}
}
