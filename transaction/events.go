package transaction

import (
	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

// Started is the event of a StartTransaction.req that the Central System
// answered with a transactionId (OCPP 1.6, section 4.8).
type Started struct {
	// ChargePoint is the identity of the Charge Point.
	ChargePoint chargepoint.Identity
	// TransactionId is the transactionId of StartTransaction.conf.
	TransactionId types.Integer
	// Request is the StartTransaction.req of the Charge Point.
	Request starttransaction.Req
	// Response is the StartTransaction.conf of the Central System, with the
	// idTagInfo that the CSMS gave.
	Response starttransaction.Conf
}

// EventName returns "TransactionStarted".
func (Started) EventName() string {
	return "TransactionStarted"
}

// MeterValuesRecorded is the event of a MeterValues.req of a transaction
// (OCPP 1.6, section 4.7).
type MeterValuesRecorded struct {
	// ChargePoint is the identity of the Charge Point.
	ChargePoint chargepoint.Identity
	// TransactionId is the transactionId of the transaction.
	TransactionId types.Integer
	// Request is the MeterValues.req of the Charge Point.
	Request metervalues.Req
}

// EventName returns "TransactionMeterValuesRecorded".
func (MeterValuesRecorded) EventName() string {
	return "TransactionMeterValuesRecorded"
}

// Stopped is the event of a StopTransaction.req (OCPP 1.6, section 4.10). The
// Central System may not know the transaction: a Charge Point that got no
// transactionId sends -1 (errata v4.0, item 3.18).
type Stopped struct {
	// ChargePoint is the identity of the Charge Point.
	ChargePoint chargepoint.Identity
	// Request is the StopTransaction.req of the Charge Point.
	Request stoptransaction.Req
	// Response is the StopTransaction.conf of the Central System, with the
	// optional idTagInfo that the CSMS gave.
	Response stoptransaction.Conf
}

// EventName returns "TransactionStopped".
func (Stopped) EventName() string {
	return "TransactionStopped"
}
