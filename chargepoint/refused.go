package chargepoint

import "encoding/json"

// CallRefused is the event of a Call that the Central System answered with a
// CallError, because its Payload breaks a rule or because the Central System
// does not handle its Action (OCPP-J 1.6, section 4.2.3). The Charge Point
// aggregate does not change.
//
// The Charge Point can discard a transaction message after its last retry
// (OCPP 1.6, section 3.7.1). The event keeps the Payload, so what the message
// reported is not lost.
type CallRefused struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Action is the Action of the Call. It can be one that OCPP 1.6 does not
	// have.
	Action string
	// UniqueId is the UniqueId of the Call.
	UniqueId string
	// ErrorCode is the ErrorCode of the CallError (OCPP-J 1.6, Table 7).
	ErrorCode string
	// ErrorDescription is the ErrorDescription of the CallError. For a
	// Payload that breaks a rule, it names the field and the rule.
	ErrorDescription string
	// Payload is the Payload of the Call, as the Charge Point sent it. It can
	// break the spec: check each value before you use it.
	Payload json.RawMessage
}

// EventName returns "ChargePointCallRefused".
func (CallRefused) EventName() string {
	return "ChargePointCallRefused"
}
