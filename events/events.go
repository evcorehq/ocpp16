package events

import "time"

// Event is a domain event of the OCPP 1.6 engine.
//
// Proposal: the name is the event type in the Events API, such as
// "ChargePointBooted".
type Event interface {
	// EventName returns the name of the event type.
	EventName() string
}

// Record is an event with the time the Central System received the message
// that caused it. The store keeps each event as a Record.
type Record struct {
	// Event is the domain event.
	Event Event
	// ReceivedAt is the time the Central System received the message.
	ReceivedAt time.Time
}
