package events

import "context"

// Event is a domain event of the OCPP 1.6 engine.
//
// Proposal: the name is the event type in the Events API, such as
// "ChargePointBooted".
type Event interface {
	// EventName returns the name of the event type.
	EventName() string
}

// Publisher sends events out of the engine.
//
// Publish returns an error when it cannot take the events. It never panics.
type Publisher interface {
	// Publish sends the events, in order.
	Publish(ctx context.Context, events ...Event) error
}
