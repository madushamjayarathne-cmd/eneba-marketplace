package platform

import (
	"context"
)

// TestCardApproved is the only card token the simulator accepts. Every other token is declined.
const TestCardApproved = "tok_test_approved"

// SimulatedPayments stands in for a real payment provider. It makes no network calls.
type SimulatedPayments struct{}

// Charge reports a decline as declined=true with a nil error. A non-nil error means the provider failed.
func (SimulatedPayments) Charge(_ context.Context, cardToken string, _ int64, _ string) (bool, error) {
	return cardToken != TestCardApproved, nil
}
