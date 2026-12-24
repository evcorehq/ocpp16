// Package events holds what every domain event of the OCPP 1.6 engine has.
//
// A domain event says what happened to an aggregate, in the words of OCPP
// 1.6: a Charge Point booted, a transaction started. The domain packages
// define their own events, and a store keeps each one as a [Record].
//
// Proposal: events leave the engine through the outbox of the store, in the
// same database transaction as the aggregate they describe, so an event is
// never lost and never sent for a change that did not happen. The Events API
// (package grpc/events) reads them from there.
package events
