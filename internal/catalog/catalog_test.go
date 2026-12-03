package catalog

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewRejectsInvalid(t *testing.T) {
	if New(Options{}) != nil {
		t.Fatal("nil refresh must yield nil refresher")
	}
	if New(Options{Interval: time.Second}) != nil {
		t.Fatal("nil refresh must yield nil refresher")
	}
	if New(Options{Refresh: func() error { return nil }}) != nil {
		t.Fatal("zero interval must yield nil refresher")
	}
}

func TestRunOnceRetriesThenSucceeds(t *testing.T) {
	var calls int32
	r := New(Options{
		Interval:   time.Minute,
		Attempts:   3,
		RetryDelay: time.Millisecond,
		Refresh: func() error {
			if atomic.AddInt32(&calls, 1) < 3 {
				return errors.New("transient")
			}
			return nil
		},
	})
	if err := r.RunOnce(); err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("calls=%d want 3", got)
	}
}

func TestRunOnceExhaustsAttempts(t *testing.T) {
	var calls int32
	want := errors.New("boom")
	r := New(Options{
		Interval: time.Minute,
		Attempts: 2,
		Refresh: func() error {
			atomic.AddInt32(&calls, 1)
			return want
		},
	})
	if err := r.RunOnce(); !errors.Is(err, want) {
		t.Fatalf("err=%v want %v", err, want)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("calls=%d want 2", got)
	}
}

func TestNilRefresherIsSafe(t *testing.T) {
	var r *Refresher
	r.Start()
	if err := r.RunOnce(); err != nil {
		t.Fatalf("nil RunOnce: %v", err)
	}
}
