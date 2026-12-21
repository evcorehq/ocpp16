//go:build !functional && !integration

package memstore

import (
	"errors"
	"math"
	"testing"
)

// Section 6.46 recommends unique positive transactionIds: after the
// largest OCPP 1.6 integer the store gives no id rather than a reused or
// negative one.
func TestNextTransactionId_Exhausted(t *testing.T) {
	t.Parallel()

	memory := New()

	const beforeLast = math.MaxInt32 - idStep

	memory.lastTransactionId = beforeLast

	last, err := memory.NextTransactionId(t.Context())
	if err != nil {
		t.Fatalf("NextTransactionId() error = %v", err)
	}

	if last.Value() != math.MaxInt32 {
		t.Errorf(
			"NextTransactionId() = %d, want %d",
			last.Value(),
			math.MaxInt32,
		)
	}

	_, err = memory.NextTransactionId(t.Context())
	if !errors.Is(err, errNoTransactionId) {
		t.Fatalf("NextTransactionId() error = %v, want errNoTransactionId", err)
	}
}
