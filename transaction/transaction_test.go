//go:build !functional && !integration

package transaction_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/transaction"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	identity      chargepoint.Identity = "CP001"
	timestamp     string               = "2026-12-20T10:00:00Z"
	connectorId   int                  = 1
	meterStart    int                  = 0
	meterStop     int                  = 100
	transactionId int                  = 7
	otherId       int                  = 8
)

func integer(t *testing.T, value int) types.Integer {
	t.Helper()

	result, err := types.NewInteger(value)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func dateTime(t *testing.T) types.DateTime {
	t.Helper()

	result, err := types.NewDateTime(timestamp)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func startRequest(t *testing.T) starttransaction.Req {
	t.Helper()

	tag, err := types.NewCiString20Type("TAG001")
	if err != nil {
		t.Fatal(err)
	}

	request, err := starttransaction.NewReq(starttransaction.ReqFields{
		ConnectorId:   integer(t, connectorId),
		IdTag:         types.NewIdToken(tag),
		MeterStart:    integer(t, meterStart),
		ReservationId: nil,
		Timestamp:     dateTime(t),
	})
	if err != nil {
		t.Fatal(err)
	}

	return request
}

func stopRequest(t *testing.T, value int) stoptransaction.Req {
	t.Helper()

	request, err := stoptransaction.NewReq(stoptransaction.ReqFields{
		IdTag:           nil,
		MeterStop:       integer(t, meterStop),
		Timestamp:       dateTime(t),
		TransactionId:   integer(t, value),
		Reason:          nil,
		TransactionData: nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	return request
}

func startResponse(t *testing.T, value int) starttransaction.Conf {
	t.Helper()

	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatusAccepted,
	})
	if err != nil {
		t.Fatal(err)
	}

	response, err := starttransaction.NewConf(starttransaction.ConfFields{
		IdTagInfo:     info,
		TransactionId: integer(t, value),
	})
	if err != nil {
		t.Fatal(err)
	}

	return response
}

// stopResponse builds a StopTransaction.conf (section 6.50) without
// idTagInfo.
func stopResponse(t *testing.T) stoptransaction.Conf {
	t.Helper()

	response, err := stoptransaction.NewConf(stoptransaction.ConfFields{
		IdTagInfo: nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	return response
}

// start returns a running transaction with transactionId.
func start(t *testing.T) transaction.Transaction {
	t.Helper()

	started, _ := transaction.Start(
		identity,
		startRequest(t),
		startResponse(t, transactionId),
	)

	return started
}

// Section 4.8: the Central System answers StartTransaction.req with a
// transactionId and an idTagInfo.
func TestStart(t *testing.T) {
	t.Parallel()

	started, event := transaction.Start(
		identity,
		startRequest(t),
		startResponse(t, transactionId),
	)

	if started.ChargePoint() != identity {
		t.Errorf("ChargePoint() = %q", started.ChargePoint())
	}

	if started.TransactionId().Value() != int32(transactionId) {
		t.Errorf("TransactionId() = %d", started.TransactionId().Value())
	}

	if started.StartRequest().ConnectorId().Value() != int32(connectorId) {
		t.Errorf("StartRequest() = %+v", started.StartRequest())
	}

	if _, ok := started.StopRequest(); ok {
		t.Error("StopRequest() reports a stop while the transaction runs")
	}

	if event.EventName() != "TransactionStarted" {
		t.Errorf("EventName() = %q", event.EventName())
	}
}

// Section 4.8: the transaction and its event keep the response, with the
// idTagInfo that the CSMS gave.
func TestStart_Response(t *testing.T) {
	t.Parallel()

	started, event := transaction.Start(
		identity,
		startRequest(t),
		startResponse(t, transactionId),
	)

	if started.StartResponse().IdTagInfo().Status() !=
		types.AuthorizationStatusAccepted {
		t.Errorf("StartResponse() = %+v", started.StartResponse())
	}

	if event.ChargePoint != identity ||
		event.TransactionId.Value() != int32(transactionId) ||
		event.Response.TransactionId() != started.TransactionId() {
		t.Errorf("event = %+v", event)
	}
}

func TestStop(t *testing.T) {
	t.Parallel()

	started := start(t)

	stopped, event, err := started.Stop(
		stopRequest(t, transactionId),
		stopResponse(t),
	)
	if err != nil {
		t.Fatalf("Stop() error = %v", err)
	}

	request, ok := stopped.StopRequest()
	if !ok || request.MeterStop().Value() != int32(meterStop) {
		t.Errorf("StopRequest() = %+v, %v", request, ok)
	}

	if event.ChargePoint != identity {
		t.Errorf("event = %+v", event)
	}

	if event.EventName() != "TransactionStopped" {
		t.Errorf("EventName() = %q", event.EventName())
	}
}

func TestStop_TransactionIdMismatch(t *testing.T) {
	t.Parallel()

	started := start(t)

	unchanged, _, err := started.Stop(stopRequest(t, otherId), stopResponse(t))
	if !errors.Is(err, transaction.ErrTransactionIdMismatch) {
		t.Fatalf("Stop() error = %v, want ErrTransactionIdMismatch", err)
	}

	if _, ok := unchanged.StopRequest(); ok {
		t.Error("Stop() changed the transaction on an error")
	}
}

func TestStop_AlreadyStopped(t *testing.T) {
	t.Parallel()

	started := start(t)

	stopped, _, err := started.Stop(
		stopRequest(t, transactionId),
		stopResponse(t),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = stopped.Stop(stopRequest(t, transactionId), stopResponse(t))
	if !errors.Is(err, transaction.ErrStopped) {
		t.Fatalf("Stop() error = %v, want ErrStopped", err)
	}
}
