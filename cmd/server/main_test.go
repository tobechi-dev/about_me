package main

import (
	"context"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestWatchShutdownSignalsForcesExitOnSecondSignal(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	signals := make(chan os.Signal, 2)
	forced := make(chan struct{}, 1)
	finished := make(chan struct{})

	go func() {
		watchShutdownSignals(cancel, done, signals, func() {
			forced <- struct{}{}
		})
		close(finished)
	}()

	signals <- os.Interrupt
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("first signal did not cancel the context")
	}
	select {
	case <-finished:
		t.Fatal("signal watcher stopped before the shutdown window ended")
	default:
	}

	signals <- syscall.SIGTERM
	select {
	case <-forced:
	case <-time.After(time.Second):
		t.Fatal("second signal did not force immediate termination")
	}
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("signal watcher did not return after the second signal")
	}
}

func TestWatchShutdownSignalsStopsWhenShutdownCompletes(t *testing.T) {
	_, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	signals := make(chan os.Signal, 2)
	forced := make(chan struct{}, 1)
	finished := make(chan struct{})

	go func() {
		watchShutdownSignals(cancel, done, signals, func() {
			forced <- struct{}{}
		})
		close(finished)
	}()

	close(done)
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("signal watcher did not stop when shutdown completed")
	}
	select {
	case <-forced:
		t.Fatal("signal watcher forced exit after shutdown completed")
	default:
	}
}
