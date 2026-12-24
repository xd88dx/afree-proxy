package kit

import (
	"context"
	"testing"
)

func TestAttemptBudget(t *testing.T) {
	t.Setenv("MAX_TOTAL_ATTEMPTS", "3")
	ctx := WithAttemptBudget(context.Background())
	for i := 0; i < 3; i++ {
		if !ConsumeAttempt(ctx) {
			t.Fatalf("attempt %d should pass", i+1)
		}
	}
	if ConsumeAttempt(ctx) {
		t.Fatal("4th attempt must be rejected")
	}
	if ConsumeAttempt(context.Background()) != true {
		t.Fatal("no-budget ctx must pass (pin/probe exempt)")
	}
	t.Setenv("MAX_TOTAL_ATTEMPTS", "0")
	ctx2 := WithAttemptBudget(context.Background())
	for i := 0; i < 10; i++ {
		if !ConsumeAttempt(ctx2) {
			t.Fatal("disabled budget must pass")
		}
	}
}
