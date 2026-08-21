package coldchainreceipt_test

import (
	"errors"
	"testing"
	"transitmesh/internal/scenarios/coldchainreceipt"
)

func TestColdChainReceiptRetryPublicBehavior(t *testing.T) {
	c := coldchainreceipt.NewCoordinator()
	calls := 0
	failure := errors.New("database unavailable")
	if err := c.Acknowledge("telemetry-9", func() error { calls++; return failure }); !errors.Is(err, failure) {
		t.Fatalf("expected first failure, got %v", err)
	}
	if err := c.Acknowledge("telemetry-9", func() error { calls++; return nil }); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if calls != 2 {
		t.Fatalf("retry commit called %d times total", calls)
	}
	if !c.Persisted("telemetry-9") {
		t.Fatal("successful retry was not persisted")
	}
}
