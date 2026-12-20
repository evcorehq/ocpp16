// Package events holds the events port of the OCPP 1.6 engine.
//
// A domain event says what happened to an aggregate, in the words of OCPP
// 1.6: a Charge Point booted, a transaction started. The domain packages
// define their own events. This package defines only what every event has
// and the port that carries events out of the engine. The Events API of the
// engine is built on this port.
//
// Proposal: events leave the engine through the outbox of the store, in the
// same database transaction as the aggregate they describe, so an event is
// never lost and never sent for a change that did not happen.
package events
