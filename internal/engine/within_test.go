package engine

import (
	"testing"
	"time"
)

type stuckCloser struct{ release chan struct{} }

func (s stuckCloser) Close() error { <-s.release; return nil }

func TestWithinLeavesHangingStep(t *testing.T) {
	e := &Engine{}
	stuck := stuckCloser{make(chan struct{})}
	defer close(stuck.release)
	t0 := time.Now()
	if e.within(100*time.Millisecond, "test", func() { stuck.Close() }) {
		t.Error("a hanging step was reported as done")
	}
	if d := time.Since(t0); d > 2*time.Second {
		t.Errorf("waited %v", d)
	}
	if !e.within(time.Second, "test", func() {}) {
		t.Error("a quick step was reported as hanging")
	}
}
