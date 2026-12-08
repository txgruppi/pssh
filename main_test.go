package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestSkipIfInterrupted(t *testing.T) {
	if err := skipIfInterrupted(context.Background()); err != nil {
		t.Fatalf("active ctx: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !errors.Is(skipIfInterrupted(ctx), context.Canceled) {
		t.Fatalf("canceled ctx: got %v", skipIfInterrupted(ctx))
	}
}

func TestExitStatus(t *testing.T) {
	if got := exitStatus(nil); got != 0 {
		t.Fatalf("nil: %d", got)
	}
	if got := exitStatus(context.Canceled); got != 130 {
		t.Fatalf("canceled: %d", got)
	}
	if got := exitStatus(fmt.Errorf("wrap: %w", context.Canceled)); got != 130 {
		t.Fatalf("wrapped canceled: %d", got)
	}
	if got := exitStatus(errors.New("boom")); got != 1 {
		t.Fatalf("other: %d", got)
	}
}

func TestFinishWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	if err := finishWait(ctx, nil); err != nil {
		t.Fatalf("ok: %v", err)
	}

	hostErr := errors.New("host failed")
	if err := finishWait(ctx, hostErr); !errors.Is(err, hostErr) {
		t.Fatalf("host err: %v", err)
	}

	cancel()
	if !errors.Is(finishWait(ctx, nil), context.Canceled) {
		t.Fatalf("interrupt after success: %v", finishWait(ctx, nil))
	}
	if !errors.Is(finishWait(ctx, context.Canceled), context.Canceled) {
		t.Fatalf("interrupt with skipped hosts: %v", finishWait(ctx, context.Canceled))
	}
	if err := finishWait(ctx, hostErr); !errors.Is(err, hostErr) {
		t.Fatalf("host err wins over interrupt: %v", err)
	}
}
