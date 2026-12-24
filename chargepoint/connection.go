package chargepoint

// Connected is the event of a Charge Point that opened its WebSocket
// connection (OCPP-J 1.6, section 3). The Charge Point aggregate keeps no
// state for it.
type Connected struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Subprotocol is the subprotocol agreed in the handshake (OCPP-J 1.6,
	// section 3.2), such as "ocpp1.6".
	Subprotocol string
}

// EventName returns "ChargePointConnected".
func (Connected) EventName() string {
	return "ChargePointConnected"
}

// Disconnected is the event of a Charge Point whose WebSocket connection
// closed. The Charge Point aggregate keeps no state for it.
type Disconnected struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Code is the WebSocket close code (RFC 6455, section 7.4): 1006 when
	// the connection dropped without a close frame.
	Code uint16
	// Reason is the close reason. It is empty when there was none.
	Reason string
}

// EventName returns "ChargePointDisconnected".
func (Disconnected) EventName() string {
	return "ChargePointDisconnected"
}
