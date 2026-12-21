//go:build !functional && !integration

package transaction_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpp16/transaction"
	"github.com/evcorehq/ocpp16messages/metervalues"
	types "github.com/evcorehq/ocpp16types"
)

const (
	raw        = "1500"
	fractional = "15.25"
	twoValues  = 2
)

func sampledValue(
	t *testing.T,
	value string,
	format *types.ValueFormat,
) types.SampledValue {
	t.Helper()

	sampled, err := types.NewSampledValue(types.SampledValueFields{
		Value:     value,
		Context:   nil,
		Format:    format,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	return sampled
}

// meterRequest builds a MeterValues.req (section 6.31) with one
// MeterValue. A nil named leaves transactionId out.
func meterRequest(t *testing.T, named *types.Integer) metervalues.Req {
	t.Helper()

	value, err := types.NewMeterValue(types.MeterValueFields{
		Timestamp:    dateTime(t),
		SampledValue: []types.SampledValue{sampledValue(t, raw, nil)},
	})
	if err != nil {
		t.Fatal(err)
	}

	request, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   integer(t, connectorId),
		TransactionId: named,
		MeterValue:    []types.MeterValue{value},
	})
	if err != nil {
		t.Fatal(err)
	}

	return request
}

// Section 4.7: the transaction keeps every MeterValue as reported, also
// after it stopped (section 3.7.1, queued messages).
func TestRecordMeterValues(t *testing.T) {
	t.Parallel()

	named := integer(t, transactionId)

	recorded, event, err := start(t).RecordMeterValues(meterRequest(t, &named))
	if err != nil {
		t.Fatalf("RecordMeterValues() error = %v", err)
	}

	if event.EventName() != "TransactionMeterValuesRecorded" ||
		event.ChargePoint != identity ||
		event.TransactionId.Value() != int32(transactionId) {
		t.Errorf("event = %+v", event)
	}

	stopped, _, err := recorded.Stop(
		stopRequest(t, transactionId),
		stopResponse(t),
	)
	if err != nil {
		t.Fatal(err)
	}

	late, _, err := stopped.RecordMeterValues(meterRequest(t, &named))
	if err != nil {
		t.Fatalf("RecordMeterValues() after Stop error = %v", err)
	}

	if got := len(late.MeterValues()); got != twoValues {
		t.Errorf("len(MeterValues()) = %d, want 2", got)
	}

	if len(recorded.MeterValues()) != len(event.Request.MeterValue()) {
		t.Error("RecordMeterValues() changed an older copy")
	}
}

// A MeterValues.req that names another transactionId, or none, is not
// recorded on the transaction.
func TestRecordMeterValues_TransactionIdMismatch(t *testing.T) {
	t.Parallel()

	other := integer(t, otherId)

	for name, named := range map[string]*types.Integer{
		"another transactionId": &other,
		"no transactionId":      nil,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			checkNotRecorded(t, meterRequest(t, named))
		})
	}
}

func checkNotRecorded(t *testing.T, request metervalues.Req) {
	t.Helper()

	unchanged, _, err := start(t).RecordMeterValues(request)
	if !errors.Is(err, transaction.ErrTransactionIdMismatch) {
		t.Fatalf("RecordMeterValues() error = %v", err)
	}

	if values := unchanged.MeterValues(); values != nil {
		t.Errorf("RecordMeterValues() changed the transaction: %v", values)
	}
}

// Section 7.43: value is a Raw (decimal) number or SignedData; format is
// Raw when absent.
func TestValue(t *testing.T) {
	t.Parallel()

	rawFormat := types.ValueFormatRaw

	for _, sampled := range []types.SampledValue{
		sampledValue(t, fractional, nil),
		sampledValue(t, fractional, &rawFormat),
	} {
		value, err := transaction.Value(sampled)
		if err != nil {
			t.Fatalf("Value(%s) error = %v", sampled, err)
		}

		if value.String() != fractional {
			t.Errorf("Value() = %s, want %s", value, fractional)
		}
	}
}

func TestValue_SignedData(t *testing.T) {
	t.Parallel()

	signed := types.ValueFormatSignedData

	_, err := transaction.Value(sampledValue(t, "A1B2C3", &signed))
	if !errors.Is(err, transaction.ErrSignedData) {
		t.Fatalf("Value() error = %v, want ErrSignedData", err)
	}
}

func TestValue_NotDecimal(t *testing.T) {
	t.Parallel()

	_, err := transaction.Value(sampledValue(t, "n/a", nil))
	if !errors.Is(err, types.ErrInvalidValue) {
		t.Fatalf("Value() error = %v, want ErrInvalidValue", err)
	}
}
