//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/dispatch"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16/transaction"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/signcertificate"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	chargePointId = "CP001"
	callId        = "19223201"
	// centralSystemTime is the clock of the Central System in the tests.
	centralSystemTime = "2026-12-21T13:00:00Z"
	// mismatch is the message of a test that compares two values.
	mismatch      = "got %s\nwant %s"
	vendorPayload = `{"vendorId":"com.example"}`
	tagPayload    = `{"idTag":"B4A63CDF"}`
	bootPayload   = `{"chargePointVendor":"VendorX",` +
		`"chargePointModel":"ModelY"}`
	startPayload = `{"connectorId":1,"idTag":"B4A63CDF","meterStart":0,` +
		`"timestamp":"2026-12-21T12:00:00Z"}`
	stopPayload = `{"idTag":"B4A63CDF","meterStop":2000,` +
		`"timestamp":"2026-12-21T12:30:00Z","transactionId":1}`
	meterPayload = `{"connectorId":1,"transactionId":1,"meterValue":[` +
		`{"timestamp":"2026-12-21T12:10:00Z","sampledValue":` +
		`[{"value":"1234.5"}]}]}`
	// interval is the heartbeat interval that the fake Decider gives.
	interval = 300
	// connectorId is the connector of the tests.
	connectorId = 1
	// deciderWait is how long a test waits for a Decider that never
	// answers.
	deciderWait = 50 * time.Millisecond
	// emptyConf is the CallResult of a .conf without fields.
	emptyConf = `[3,"19223201",{}]`
	// The names of the events of a transaction.
	transactionStarted = "TransactionStarted"
	transactionStopped = "TransactionStopped"
	// acceptedTag is the CallResult of a .conf with idTagInfo Accepted.
	acceptedTag = `[3,"19223201",{"idTagInfo":{"status":"Accepted"}}]`
)

// noFields is a payload without fields.
const noFields = `{}`

var (
	errNoAnswer = errors.New("no answer")
	errStore    = errors.New("store is down")
)

// fakeDecider answers like the spec examples, or with err when it is set,
// or waits until ctx ends when block is set.
type fakeDecider struct {
	err   error
	block bool
}

// answering returns a fake Decider that answers.
func answering() *fakeDecider {
	return &fakeDecider{err: nil, block: false}
}

func accepted() types.IdTagInfo {
	info, _ := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatusAccepted,
	})

	return info
}

func (f fakeDecider) BootNotification(
	ctx context.Context,
	_ chargepoint.Identity,
	_ bootnotification.Req,
) (bootnotification.Conf, error) {
	err := f.answer(ctx)
	if err != nil {
		return bootnotification.Conf{}, err
	}

	heartbeatInterval, _ := types.NewInteger(interval)
	// The engine replaces the currentTime of the CSMS with its own.
	currentTime, _ := types.NewDateTime("2000-01-01T00:00:00Z")

	return bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: currentTime,
		Interval:    heartbeatInterval,
		Status:      types.RegistrationStatusAccepted,
	})
}

func (f fakeDecider) Authorize(
	ctx context.Context,
	_ chargepoint.Identity,
	_ authorize.Req,
) (authorize.Conf, error) {
	err := f.answer(ctx)
	if err != nil {
		return authorize.Conf{}, err
	}

	return authorize.NewConf(authorize.ConfFields{IdTagInfo: accepted()})
}

func (f fakeDecider) StartTransaction(
	ctx context.Context,
	_ chargepoint.Identity,
	_ starttransaction.Req,
) (types.IdTagInfo, error) {
	return accepted(), f.answer(ctx)
}

func (f fakeDecider) StopTransaction(
	ctx context.Context,
	_ chargepoint.Identity,
	_ stoptransaction.Req,
) (types.IdTagInfo, error) {
	return accepted(), f.answer(ctx)
}

func (f fakeDecider) DataTransfer(
	ctx context.Context,
	_ chargepoint.Identity,
	_ datatransfer.Req,
) (datatransfer.Conf, error) {
	err := f.answer(ctx)
	if err != nil {
		return datatransfer.Conf{}, err
	}

	return datatransfer.NewConf(datatransfer.ConfFields{
		Status: types.DataTransferStatusUnknownVendorId,
		Data:   nil,
	})
}

func (f fakeDecider) SignCertificate(
	ctx context.Context,
	_ chargepoint.Identity,
	_ signcertificate.Req,
) (signcertificate.Conf, error) {
	err := f.answer(ctx)
	if err != nil {
		return signcertificate.Conf{}, err
	}

	return signcertificate.NewConf(signcertificate.ConfFields{
		Status: types.GenericStatusEnumTypeAccepted,
	})
}

// answer returns the error of the fake Decider.
func (f fakeDecider) answer(ctx context.Context) error {
	if f.block {
		<-ctx.Done()

		return fmt.Errorf("fake Decider: %w", ctx.Err())
	}

	return f.err
}

// bootDecider answers a BootNotification.req with status.
type bootDecider struct {
	fakeDecider

	status types.RegistrationStatus
}

func (b bootDecider) BootNotification(
	context.Context, chargepoint.Identity, bootnotification.Req,
) (bootnotification.Conf, error) {
	seconds, _ := types.NewInteger(interval)
	currentTime, _ := types.NewDateTime(centralSystemTime)

	return bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: currentTime,
		Interval:    seconds,
		Status:      b.status,
	})
}

// unknownVendor answers a DataTransfer.req with UnknownVendorId and data.
type unknownVendor struct {
	fakeDecider
}

func (unknownVendor) DataTransfer(
	context.Context, chargepoint.Identity, datatransfer.Req,
) (datatransfer.Conf, error) {
	data := "why"

	return datatransfer.NewConf(datatransfer.ConfFields{
		Status: types.DataTransferStatusUnknownVendorId,
		Data:   &data,
	})
}

// failingStore is a store that cannot save a Charge Point or list its
// transactions.
type failingStore struct {
	*memstore.Store
}

func (failingStore) SaveChargePoint(
	context.Context,
	chargepoint.ChargePoint,
	...events.Record,
) error {
	return errStore
}

func (failingStore) Transactions(
	context.Context, chargepoint.Identity, *types.Integer, int,
) ([]transaction.Transaction, error) {
	return nil, errStore
}

func newDispatcher(
	store dispatch.Store,
	decider *fakeDecider,
) *dispatch.Dispatcher {
	config := dispatch.Config{
		Store: store, Decider: nil, Now: clock, ReceivedAt: time.Time{},
	}
	if decider != nil {
		config.Decider = *decider
	}

	return dispatch.New(config)
}

// handle sends one Call and returns the JSON text of the answer.
func handle(
	t *testing.T,
	dispatcher *dispatch.Dispatcher,
	action ocpp16j.Action,
	payload string,
) (string, error) {
	t.Helper()

	answer, err := dispatcher.HandleCall(
		context.Background(), chargePointId, stationCall(t, action, payload),
	)

	return asText(t, answer), err
}

// mustHandle sends one Call, checks its answer and that the Central System
// reports no fault.
func mustHandle(
	t *testing.T,
	dispatcher *dispatch.Dispatcher,
	action ocpp16j.Action,
	payload, want string,
) {
	t.Helper()

	got, err := handle(t, dispatcher, action, payload)
	if err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf(mismatch, got, want)
	}
}

// BootNotification.conf takes status and interval from the Decider and
// currentTime from the Central System (OCPP 1.6, sections 4.2 and 6.4).
// The Charge Point is stored with its status.
func TestHandleCall_BootNotificationAccepted(t *testing.T) {
	t.Parallel()

	store := memstore.New()

	mustHandle(t, newDispatcher(store, answering()),
		ocpp16j.ActionBootNotification, bootPayload,
		`[3,"19223201",{"currentTime":"`+centralSystemTime+`",`+
			`"interval":300,"status":"Accepted"}]`)

	stored, err := store.ChargePoint(context.Background(), chargePointId)
	if err != nil {
		t.Fatal(err)
	}

	if stored.RegistrationStatus() != types.RegistrationStatusAccepted {
		t.Errorf("stored status %q", stored.RegistrationStatus())
	}
}

// Without an answer of the Decider, BootNotification gets status Pending
// with the retry interval (ADR 0017; OCPP 1.6, section 7.38).
func TestHandleCall_BootNotificationFallback(t *testing.T) {
	t.Parallel()

	want := `[3,"19223201",{"currentTime":"` + centralSystemTime + `",` +
		`"interval":15,"status":"Pending"}]`

	for name, decider := range map[string]*fakeDecider{
		"no Decider":            nil,
		"the Decider fails":     {err: errNoAnswer, block: false},
		"the Decider times out": {err: nil, block: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			checkBoot(t, decider, want)
		})
	}
}

// The Charge Point gets the fallback of the spec, and the caller gets the error
// of the Decider, so that it can log why the CSMS gave no answer.
func TestHandleCall_FallbackReportsDecider(t *testing.T) {
	t.Parallel()

	failing := &fakeDecider{err: errNoAnswer, block: false}

	for action, payload := range map[ocpp16j.Action]string{
		ocpp16j.ActionAuthorize:        tagPayload,
		ocpp16j.ActionBootNotification: bootPayload,
		ocpp16j.ActionDataTransfer:     vendorPayload,
		ocpp16j.ActionSignCertificate:  `{"csr":"PEM"}`,
		ocpp16j.ActionStartTransaction: startPayload,
		ocpp16j.ActionStopTransaction:  stopPayload,
	} {
		_, err := handle(t, newDispatcher(memstore.New(), failing),
			action, payload)
		if !errors.Is(err, errNoAnswer) {
			t.Errorf("%s: err = %v, want that of the Decider", action, err)
		}
	}
}

// "the data element SHALL not be present" in a DataTransfer.conf with status
// UnknownVendorId (OCPP 1.6, section 4.3). Such an answer of the Decider
// counts as no answer.
func TestHandleCall_DataTransferUnknownVendorWithData(t *testing.T) {
	t.Parallel()

	store := memstore.New()

	answer, err := dispatch.New(dispatch.Config{
		Store:      store,
		Decider:    unknownVendor{fakeDecider: *answering()},
		Now:        clock,
		ReceivedAt: time.Time{},
	}).HandleCall(
		context.Background(), chargePointId,
		stationCall(t, ocpp16j.ActionDataTransfer,
			vendorPayload),
	)
	if err == nil {
		t.Error("err = nil, want the reason")
	}

	isInternalError(t, answer)
	checkEvents(t, store)
}

// Authorize.conf is the answer of the Decider (OCPP 1.6, section 4.1).
func TestHandleCall_Authorize(t *testing.T) {
	t.Parallel()

	mustHandle(t, newDispatcher(memstore.New(), answering()),
		ocpp16j.ActionAuthorize, tagPayload, acceptedTag)
}

// DataTransfer passes through untouched: the Decider's answer goes back,
// and the request and the answer are one event (OCPP 1.6, section 4.3).
func TestHandleCall_DataTransfer(t *testing.T) {
	t.Parallel()

	store := memstore.New()

	mustHandle(t, newDispatcher(store, answering()),
		ocpp16j.ActionDataTransfer,
		`{"vendorId":"com.example","messageId":"Hello","data":"{\"a\":1}"}`,
		`[3,"19223201",{"status":"UnknownVendorId"}]`)

	checkEvents(t, store, "ChargePointDataTransferred")

	for _, saved := range store.Events() {
		event, isTransfer := saved.Event.(chargepoint.DataTransferred)
		if !isTransfer {
			t.Fatalf("got %T, want chargepoint.DataTransferred", saved.Event)
		}

		if data := event.Request.Data(); data == nil || *data != `{"a":1}` {
			t.Errorf("data %v, want it untouched", data)
		}
	}
}

// Without a Decider the Central System implements no vendorId, so
// DataTransfer gets UnknownVendorId (OCPP 1.6, section 4.3). A Decider that
// gives no answer gets the fallback of ADR 0017, CALLERROR InternalError,
// and nothing is saved.
func TestHandleCall_DataTransferWithoutAnswer(t *testing.T) {
	t.Parallel()

	mustHandle(t, newDispatcher(memstore.New(), nil),
		ocpp16j.ActionDataTransfer, vendorPayload,
		`[3,"19223201",{"status":"UnknownVendorId"}]`)

	store := memstore.New()

	answer, err := newDispatcher(
		store, &fakeDecider{err: errNoAnswer, block: false},
	).HandleCall(
		context.Background(), chargePointId,
		stationCall(t, ocpp16j.ActionDataTransfer, vendorPayload),
	)
	if err == nil {
		t.Error("err = nil, want the reason")
	}

	isInternalError(t, answer)
	checkEvents(t, store)
}

// A fault in the answer of the CSMS is not a fault of the Charge Point: the
// Charge Point gets InternalError, and there is no refused CALL.
func TestHandleCall_faultInTheAnswer(t *testing.T) {
	t.Parallel()

	_, fault := ocpp16j.DecodePayload[authorize.Conf]([]byte(noFields))
	store := memstore.New()

	answer, err := newDispatcher(
		store, &fakeDecider{err: fault, block: false},
	).HandleCall(
		context.Background(), chargePointId,
		stationCall(t, ocpp16j.ActionAuthorize, `{"idTag":"A1"}`),
	)
	if fault == nil || !errors.Is(err, fault) {
		t.Errorf("err = %v, want %v", err, fault)
	}

	isInternalError(t, answer)
	checkEvents(t, store)
}

// The last StatusNotification that arrives is stored, also with an older
// timestamp (OCPP 1.6, section 4.9). The answer has no fields (section 6.48).
func TestHandleCall_StatusNotification(t *testing.T) {
	t.Parallel()

	store := memstore.New()
	dispatcher := newDispatcher(store, nil)

	mustHandle(t, dispatcher, ocpp16j.ActionStatusNotification,
		`{"connectorId":1,"errorCode":"NoError","status":"Charging",`+
			`"timestamp":"2026-12-21T12:00:00Z"}`, emptyConf)
	mustHandle(t, dispatcher, ocpp16j.ActionStatusNotification,
		`{"connectorId":1,"errorCode":"NoError","status":"Available",`+
			`"timestamp":"2026-12-21T11:00:00Z"}`, emptyConf)

	checkStatus(t, store, types.ChargePointStatusAvailable)
	checkEvents(t, store,
		"ChargePointStatusReported", "ChargePointStatusReported")
}

// The status of a diagnostics upload and of a firmware update is one event
// each (OCPP 1.6, sections 4.4 and 4.5). The answers have no fields.
func TestHandleCall_ProgressReports(t *testing.T) {
	t.Parallel()

	store := memstore.New()
	dispatcher := newDispatcher(store, nil)

	const (
		upload = `{"status":"Uploaded"}`
		update = `{"status":"Installed"}`
	)

	mustHandle(t, dispatcher, ocpp16j.ActionDiagnosticsStatusNotification,
		upload, emptyConf)
	mustHandle(t, dispatcher, ocpp16j.ActionFirmwareStatusNotification,
		update, emptyConf)

	checkEvents(t, store,
		"ChargePointDiagnosticsStatusReported",
		"ChargePointFirmwareStatusReported")
	checkReports(t, store, upload, update)
}

// checkReports checks the requests in the events of the store.
func checkReports(t *testing.T, store *memstore.Store, want ...string) {
	t.Helper()

	got := make([]string, len(store.Events()))

	for index, saved := range store.Events() {
		switch event := saved.Event.(type) {
		case chargepoint.DiagnosticsStatusReported:
			got[index] = encoded(t, event.Request)
		case chargepoint.FirmwareStatusReported:
			got[index] = encoded(t, event.Request)
		case chargepoint.SecurityEventReported:
			got[index] = encoded(t, event.Request)
		case chargepoint.LogStatusReported:
			got[index] = encoded(t, event.Request)
		case chargepoint.SignedFirmwareStatusReported:
			got[index] = encoded(t, event.Request)
		default:
			t.Fatalf("event %T, want a report", event)
		}
	}

	if !slices.Equal(got, want) {
		t.Errorf("requests %q, want %q", got, want)
	}
}

// encoded returns the JSON text of a message.
func encoded[P ocpp16j.Payload](t *testing.T, message P) string {
	t.Helper()

	payload, err := ocpp16j.EncodePayload(message)
	if err != nil {
		t.Fatal(err)
	}

	return string(payload)
}

// A transaction runs from StartTransaction to StopTransaction (OCPP 1.6,
// sections 4.8, 4.7 and 4.10). The Central System issues the transactionId,
// the Decider gives the idTagInfo, and the meter values go to the
// transaction.
func TestHandleCall_Transaction(t *testing.T) {
	t.Parallel()

	store := memstore.New()
	dispatcher := newDispatcher(store, answering())

	mustHandle(t, dispatcher, ocpp16j.ActionStartTransaction, startPayload,
		`[3,"19223201",{"idTagInfo":{"status":"Accepted"},"transactionId":1}]`)
	mustHandle(t, dispatcher, ocpp16j.ActionMeterValues, meterPayload,
		emptyConf)
	mustHandle(t, dispatcher, ocpp16j.ActionStopTransaction, stopPayload,
		acceptedTag)

	checkEvents(t, store,
		transactionStarted, "TransactionMeterValuesRecorded",
		transactionStopped)
}

// A Charge Point resends a StopTransaction.req whose conf it lost (OCPP
// 1.6, section 3.7.1). The resent request gets its conf again, and the
// transaction stops once.
func TestHandleCall_StopTransactionResent(t *testing.T) {
	t.Parallel()

	store := memstore.New()
	dispatcher := newDispatcher(store, answering())

	mustHandle(t, dispatcher, ocpp16j.ActionStartTransaction, startPayload,
		`[3,"19223201",{"idTagInfo":{"status":"Accepted"},"transactionId":1}]`)
	mustHandle(t, dispatcher, ocpp16j.ActionStopTransaction, stopPayload,
		acceptedTag)
	mustHandle(t, dispatcher, ocpp16j.ActionStopTransaction, stopPayload,
		acceptedTag)

	checkEvents(t, store, transactionStarted, transactionStopped)
}

// Without an answer of the Decider, StartTransaction gets CALLERROR
// InternalError, so that the Charge Point retries (OCPP 1.6, section 3.7.1; ADR
// 0017). Nothing is stored.
func TestHandleCall_StartTransactionNoAnswer(t *testing.T) {
	t.Parallel()

	store := memstore.New()

	answer, err := newDispatcher(store, nil).HandleCall(
		context.Background(), chargePointId,
		stationCall(t, ocpp16j.ActionStartTransaction, startPayload),
	)
	if err == nil {
		t.Error("no error, want the reason")
	}

	isInternalError(t, answer)
	checkEvents(t, store)
}

// Without an answer of the Decider, the stop is recorded all the same: "the
// Central System SHALL respond with a StopTransaction.conf", and the
// information about the idTag is optional (section 4.10). A Charge Point may
// skip a message that keeps failing (section 3.7.1), and then the stop would be
// lost.
func TestHandleCall_StopTransactionNoAnswer(t *testing.T) {
	t.Parallel()

	err := stopWith(t, &fakeDecider{err: errNoAnswer, block: false})
	if !errors.Is(err, errNoAnswer) {
		t.Errorf("err = %v, want the reason", err)
	}
}

// A Central System without a Decider does the same, and has no fault.
func TestHandleCall_StopTransactionNoDecider(t *testing.T) {
	t.Parallel()

	err := stopWith(t, nil)
	if err != nil {
		t.Errorf("err = %v, want none", err)
	}
}

// stopWith stops a transaction while csms is the Decider, and checks the conf
// and the events. It returns the fault of the Dispatcher.
func stopWith(t *testing.T, csms *fakeDecider) error {
	t.Helper()

	store := memstore.New()

	_, err := handle(t, newDispatcher(store, answering()),
		ocpp16j.ActionStartTransaction, startPayload)
	if err != nil {
		t.Fatal(err)
	}

	withData := strings.Replace(stopPayload, `"transactionId":1`,
		`"transactionId":1,"transactionData":[{"timestamp":`+
			`"2026-12-21T12:30:00Z","sampledValue":[{"value":"2000"}]}]`, once)

	answer, err := handle(t, newDispatcher(store, csms),
		ocpp16j.ActionStopTransaction, withData)
	if answer != emptyConf {
		t.Errorf(mismatch, answer, emptyConf)
	}

	checkEvents(t, store, transactionStarted, transactionStopped)

	request, stopped := onlyTransaction(t, store).StopRequest()
	if !stopped || len(request.TransactionData()) != once {
		t.Errorf("stopped %t with %d meter values, want one",
			stopped, len(request.TransactionData()))
	}

	return err
}

// once is the number of one thing.
const once = 1

// onlyTransaction returns the one transaction that the store has.
func onlyTransaction(
	t *testing.T, store *memstore.Store,
) transaction.Transaction {
	t.Helper()

	const first, enough = 0, 2

	found, err := store.Transactions(t.Context(), chargePointId, nil, enough)
	if err != nil || len(found) != once {
		t.Fatalf("%d transactions, error %v, want one", len(found), err)
	}

	return found[first]
}

// A StopTransaction.req without idTag gets a conf without idTagInfo, and the
// Decider is not asked (OCPP 1.6, section 6.50). A transactionId that the
// Central System does not know, such as -1, gets its conf too (errata v4.0,
// item 3.18), and an event: only this message has the meterStop.
func TestHandleCall_StopTransactionUnknown(t *testing.T) {
	t.Parallel()

	for _, transactionId := range []string{"-1", "7"} {
		store := memstore.New()

		mustHandle(t, newDispatcher(store, nil),
			ocpp16j.ActionStopTransaction,
			`{"meterStop":2000,"timestamp":"2026-12-21T12:30:00Z",`+
				`"transactionId":`+transactionId+`}`, emptyConf)

		checkEvents(t, store, transactionStopped)
	}
}

// MeterValues of no transaction the Central System knows, such as
// transactionId -1, go to the Charge Point (OCPP 1.6, section 4.7; errata
// v4.0, item 3.18).
func TestHandleCall_MeterValuesWithoutTransaction(t *testing.T) {
	t.Parallel()

	store := memstore.New()

	mustHandle(t, newDispatcher(store, nil), ocpp16j.ActionMeterValues,
		`{"connectorId":1,"transactionId":-1,"meterValue":[`+
			`{"timestamp":"2026-12-21T12:10:00Z","sampledValue":`+
			`[{"value":"1234.5"}]}]}`, emptyConf)

	checkEvents(t, store, "ChargePointMeterValuesRecorded")
}

// A fault of the store is a fault of the Central System: CALLERROR
// InternalError (OCPP-J 1.6, Table 7), and the error says why.
func TestHandleCall_StoreFault(t *testing.T) {
	t.Parallel()

	for action, payload := range map[ocpp16j.Action]string{
		ocpp16j.ActionBootNotification: bootPayload,
		ocpp16j.ActionStartTransaction: startPayload,
	} {
		answer, err := newDispatcher(
			failingStore{Store: memstore.New()}, answering(),
		).HandleCall(
			context.Background(), chargePointId,
			stationCall(t, action, payload),
		)
		if !errors.Is(err, errStore) {
			t.Errorf("%s: err = %v, want errStore", action, err)
		}

		isInternalError(t, answer)
	}
}

// checkRefused compares the one event of the store with want. The
// ErrorDescription of want is a part of that of the event.
func checkRefused(
	t *testing.T, store *memstore.Store, want chargepoint.CallRefused,
) {
	t.Helper()
	checkEvents(t, store, want.EventName())

	event := store.Events()[0].Event //nolint:revive // the first event

	got, ok := event.(chargepoint.CallRefused)
	if !ok || !strings.Contains(got.ErrorDescription, want.ErrorDescription) {
		t.Errorf("event %+v, want %+v", event, want)
	}

	want.ErrorDescription = got.ErrorDescription
	if !reflect.DeepEqual(got, want) {
		t.Errorf("event %+v, want %+v", got, want)
	}
}

// A refused Call leaves an event with the Payload as the Charge Point sent it,
// so a StopTransaction.req that the Charge Point discards is not lost (OCPP
// 1.6, section 3.7.1; OCPP-J 1.6 errata v1.0, item 3.1).
func TestHandleCall_CallRefused(t *testing.T) {
	t.Parallel()

	const extraField = `{"transactionId":1,"meterStop":10,` +
		`"timestamp":"2026-12-21T11:00:00Z","vendorNote":"x"}`

	for name, test := range map[string]struct {
		action  ocpp16j.Action
		payload string
		code    ocpp16j.ErrorCode
		// fault is a part of the ErrorDescription.
		fault string
	}{
		"payload breaks a rule": {
			ocpp16j.ActionStopTransaction, extraField,
			ocpp16j.ErrorCodeFormationViolation, "vendorNote",
		},
		"unknown Action": {
			"FooBar", `{"a":1}`,
			ocpp16j.ErrorCodeNotImplemented, "not known",
		},
		"Action of the Central System": {
			ocpp16j.ActionReset, `{"type":"Hard"}`,
			ocpp16j.ErrorCodeNotSupported, "not supported",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			store := memstore.New()

			answer, err := handle(
				t, newDispatcher(store, answering()), test.action, test.payload,
			)
			if err != nil || !strings.Contains(answer, test.code.String()) {
				t.Errorf("answer %s, %v; want %s", answer, err, test.code)
			}

			checkRefused(t, store, chargepoint.CallRefused{
				Identity: chargePointId, Action: test.action.String(),
				UniqueId: callId, ErrorCode: test.code.String(),
				ErrorDescription: test.fault,
				Payload:          json.RawMessage(test.payload),
			})
		})
	}
}

// A refused Call whose event cannot be saved gets InternalError.
func TestHandleCall_CallRefusedStoreFault(t *testing.T) {
	t.Parallel()

	answer, err := newDispatcher(
		failingStore{Store: memstore.New()}, answering(),
	).HandleCall(
		context.Background(), chargePointId, stationCall(t, "FooBar", noFields),
	)
	if !errors.Is(err, errStore) {
		t.Errorf("err = %v, want errStore", err)
	}

	isInternalError(t, answer)
}

// FuzzHandleCall sends any Payload under any Action. The Dispatcher never
// panics and always answers the Call with its UniqueId.
func FuzzHandleCall(f *testing.F) {
	f.Add(string(ocpp16j.ActionBootNotification), bootPayload)
	f.Add(string(ocpp16j.ActionStartTransaction), startPayload)
	f.Add(string(ocpp16j.ActionStopTransaction), stopPayload)
	f.Add(string(ocpp16j.ActionMeterValues), meterPayload)
	f.Add(string(ocpp16j.ActionAuthorize), tagPayload)
	f.Add(string(ocpp16j.ActionHeartbeat), noFields)
	f.Add(string(ocpp16j.ActionStatusNotification), `{"connectorId":-1}`)
	f.Add(string(ocpp16j.ActionDataTransfer), `{"vendorId":""}`)
	f.Add("Unknown", `null`)

	f.Fuzz(func(t *testing.T, action, payload string) {
		uniqueId, err := ocpp16j.NewUniqueId(callId)
		if err != nil {
			t.Fatal(err)
		}

		call, err := ocpp16j.NewCall(
			uniqueId, ocpp16j.Action(action), json.RawMessage(payload),
		)
		if err != nil {
			return
		}

		answer, _ := newDispatcher(memstore.New(), answering()).HandleCall(
			context.Background(), chargePointId, call,
		)
		if answer == nil || answer.UniqueId() != uniqueId {
			t.Fatalf("answer %v does not answer the Call", answer)
		}
	})
}

// checkBoot checks the BootNotification.conf when the Decider is decider, and
// that only a Decider that fails gives an error.
func checkBoot(t *testing.T, decider *fakeDecider, want string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), deciderWait)
	defer cancel()

	answer, err := newDispatcher(memstore.New(), decider).HandleCall(
		ctx,
		chargePointId,
		stationCall(t, ocpp16j.ActionBootNotification, bootPayload),
	)
	if (err != nil) != (decider != nil) {
		t.Errorf("err = %v, want it only from the Decider", err)
	}

	if got := asText(t, answer); got != want {
		t.Errorf(mismatch, got, want)
	}
}

// checkStatus checks the status that the store keeps for the connector.
func checkStatus(
	t *testing.T,
	store *memstore.Store,
	want types.ChargePointStatus,
) {
	t.Helper()

	stored, err := store.ChargePoint(context.Background(), chargePointId)
	if err != nil {
		t.Fatal(err)
	}

	connector, err := types.NewInteger(connectorId)
	if err != nil {
		t.Fatal(err)
	}

	report, found := stored.Status(connector)
	if !found || report.Request.Status() != want {
		t.Errorf("stored report %+v, want status %s", report, want)
	}
}

// checkEvents checks the names of the events in the outbox of the store.
func checkEvents(t *testing.T, store *memstore.Store, want ...string) {
	t.Helper()

	var got strings.Builder
	for _, saved := range store.Events() {
		got.WriteString(" " + saved.Event.EventName())

		if !saved.ReceivedAt.Equal(clock()) {
			t.Errorf("%s received at %s, want the Dispatcher's clock",
				saved.Event.EventName(), saved.ReceivedAt)
		}
	}

	names := strings.TrimSpace(got.String())
	if wantNames := strings.Join(want, " "); names != wantNames {
		t.Errorf("events %q, want %q", names, wantNames)
	}
}

// clock returns centralSystemTime.
func clock() time.Time {
	at, _ := time.Parse(time.RFC3339, centralSystemTime)

	return at
}

// stationCall returns the Call with the given Action and Payload, as a
// Charge Point sends it.
func stationCall(
	t *testing.T,
	action ocpp16j.Action,
	payload string,
) ocpp16j.Call {
	t.Helper()

	uniqueId, err := ocpp16j.NewUniqueId(callId)
	if err != nil {
		t.Fatal(err)
	}

	call, err := ocpp16j.NewCall(uniqueId, action, json.RawMessage(payload))
	if err != nil {
		t.Fatal(err)
	}

	return call
}

// asText returns the JSON text of a message.
func asText(t *testing.T, message ocpp16j.Message) string {
	t.Helper()

	text, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}

	return string(text)
}

// isInternalError checks that answer is a CALLERROR InternalError.
func isInternalError(t *testing.T, answer ocpp16j.Message) {
	t.Helper()

	callError, isCallError := answer.(ocpp16j.CallError)
	if !isCallError ||
		callError.ErrorCode() != ocpp16j.ErrorCodeInternalError {
		t.Errorf("got %s, want CALLERROR InternalError", asText(t, answer))
	}
}

// A Charge Point that did not get the StartTransaction.conf sends "this message
// again" (section 3.7.1). It is one transaction, so it gets the same answer.
func TestHandleCall_StartTransactionResent(t *testing.T) {
	t.Parallel()

	const answer = `[3,"19223201",{"idTagInfo":{"status":"Accepted"},` +
		`"transactionId":1}]`

	store := memstore.New()
	dispatcher := newDispatcher(store, answering())

	mustHandle(t, dispatcher, ocpp16j.ActionStartTransaction, startPayload,
		answer)
	mustHandle(t, dispatcher, ocpp16j.ActionStartTransaction, startPayload,
		answer)

	checkEvents(t, store, transactionStarted)
}

// A request that is not the same, or that comes after the end of the last
// transaction, starts a new one.
func TestHandleCall_StartTransactionNext(t *testing.T) {
	t.Parallel()

	const second = `[3,"19223201",{"idTagInfo":{"status":"Accepted"},` +
		`"transactionId":2}]`

	store := memstore.New()
	dispatcher := newDispatcher(store, answering())
	handleAll := func(action ocpp16j.Action, payload string) {
		_, err := handle(t, dispatcher, action, payload)
		if err != nil {
			t.Fatal(err)
		}
	}

	handleAll(ocpp16j.ActionStartTransaction, startPayload)
	mustHandle(t, dispatcher, ocpp16j.ActionStartTransaction,
		strings.ReplaceAll(startPayload, `"connectorId":1`, `"connectorId":2`),
		second)

	stopped := memstore.New()
	dispatcher = newDispatcher(stopped, answering())

	handleAll(ocpp16j.ActionStartTransaction, startPayload)
	handleAll(ocpp16j.ActionStopTransaction, stopPayload)
	mustHandle(t, dispatcher, ocpp16j.ActionStartTransaction, startPayload,
		second)
}
