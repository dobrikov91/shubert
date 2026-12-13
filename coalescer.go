package main

import "sync"

// Coalescer runs jobs one at a time per key and drops stale ones.
//
// While a job for a key is running, newer submissions for the same key replace
// each other, so only the most recent one runs next. Faders and knobs send a
// MIDI event for every step they move; running a command for each step queues
// seconds of outdated work, while coalescing keeps the lag to at most one
// command duration. Different keys run independently.
//
// The zero value is ready to use.
type Coalescer struct {
	mu      sync.Mutex
	running map[string]bool
	pending map[string]func()
	wg      sync.WaitGroup
}

// Submit schedules job for key and returns immediately.
func (c *Coalescer) Submit(key string, job func()) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running == nil {
		c.running = make(map[string]bool)
		c.pending = make(map[string]func())
	}

	if c.running[key] {
		// replace any older pending job: only the latest value matters
		c.pending[key] = job
		return
	}

	c.running[key] = true
	c.wg.Add(1)
	go c.run(key, job)
}

func (c *Coalescer) run(key string, job func()) {
	defer c.wg.Done()
	for job != nil {
		job()

		c.mu.Lock()
		job = c.pending[key]
		delete(c.pending, key)
		if job == nil {
			c.running[key] = false
		}
		c.mu.Unlock()
	}
}

// Wait blocks until all submitted jobs have finished.
func (c *Coalescer) Wait() {
	c.wg.Wait()
}
