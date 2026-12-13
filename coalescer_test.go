package main

import (
	"dobrikov91/shubert/model"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// recorder collects executed job values in order.
type recorder struct {
	mu     sync.Mutex
	values []int
}

func (r *recorder) add(v int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values = append(r.values, v)
}

func (r *recorder) get() []int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]int(nil), r.values...)
}

func TestCoalescerRunsLatestOnly(t *testing.T) {
	var c Coalescer
	var rec recorder
	release := make(chan struct{})
	started := make(chan struct{})

	// first job blocks until released
	c.Submit("fader", func() {
		close(started)
		<-release
		rec.add(1)
	})
	<-started

	// these arrive while the first job is still running
	for v := 2; v <= 50; v++ {
		v := v
		c.Submit("fader", func() { rec.add(v) })
	}

	close(release)
	c.Wait()

	got := rec.get()
	if len(got) != 2 || got[0] != 1 || got[1] != 50 {
		t.Fatalf("expected [1 50] (first, then only the latest), got %v", got)
	}
}

func TestCoalescerIdleKeyRunsImmediately(t *testing.T) {
	var c Coalescer
	var rec recorder

	for v := 1; v <= 3; v++ {
		v := v
		c.Submit("knob", func() { rec.add(v) })
		c.Wait() // previous job done before the next submission: nothing is dropped
	}

	got := rec.get()
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Fatalf("expected [1 2 3], got %v", got)
	}
}

func TestCoalescerKeysAreIndependent(t *testing.T) {
	var c Coalescer
	release := make(chan struct{})
	started := make(chan struct{})
	otherDone := make(chan struct{})

	c.Submit("a", func() {
		close(started)
		<-release
	})
	<-started

	// key "b" must not wait for the blocked key "a"
	c.Submit("b", func() { close(otherDone) })

	select {
	case <-otherDone:
	case <-time.After(2 * time.Second):
		t.Fatal("job for key b was blocked by key a")
	}

	close(release)
	c.Wait()
}

func TestEventKeyIgnoresValue(t *testing.T) {
	a := model.Event{Device: "dev", Channel: 0, Key: 7, Value: 10}
	b := model.Event{Device: "dev", Channel: 0, Key: 7, Value: 99}
	other := model.Event{Device: "dev", Channel: 0, Key: 8, Value: 10}

	if eventKey(a) != eventKey(b) {
		t.Errorf("same control with different values must share a key")
	}
	if eventKey(a) == eventKey(other) {
		t.Errorf("different controls must have different keys")
	}
}

// A fast fader sweep must end on the final value without replaying every step.
func TestDispatchOnChangeCoalesces(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "values.txt")

	config, err := model.NewConfig(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatalf("cant create config %v", err)
	}
	fader := model.Event{Device: "kb", Channel: 0, Key: 0, Value: 0}
	config.AddCommand(model.Command{
		Event:   fader,
		Trigger: "OnChange",
		// slow command, like curl to an HTTP API
		Command: "sh -c 'echo $VALUE >> " + out + "; sleep 0.05'",
	})

	c := Controller{Config: config}

	const steps = 40
	for v := 1; v <= steps; v++ {
		e := fader
		e.Value = v
		c.dispatch(e) // must not block on the running command
	}
	c.onChange.Wait()

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("command never ran: %v", err)
	}
	lines := strings.Fields(string(data))
	if len(lines) == 0 || lines[len(lines)-1] != "40" {
		t.Fatalf("last applied value must be 40, got %v", lines)
	}
	if len(lines) >= steps {
		t.Fatalf("expected intermediate values to be dropped, ran %d of %d", len(lines), steps)
	}
}

// Press commands keep running synchronously and in order.
func TestDispatchOnPressRunsEveryEvent(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "presses.txt")

	config, err := model.NewConfig(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatalf("cant create config %v", err)
	}
	button := model.Event{Device: "kb", Channel: 0, Key: 32, Value: 0}
	config.AddCommand(model.Command{
		Event:   button,
		Trigger: "OnPress",
		Command: "sh -c 'echo $VALUE >> " + out + "'",
	})

	c := Controller{Config: config}
	for i := 0; i < 3; i++ {
		e := button
		e.Value = 127
		c.dispatch(e)
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("command never ran: %v", err)
	}
	if n := len(strings.Fields(string(data))); n != 3 {
		t.Fatalf("expected 3 press commands, got %d", n)
	}
}
