// Package ocpp16 is the Central System side of OCPP 1.6 (Edition 2) as an
// embeddable Go library.
//
// OCPP 1.6 names the two actors the Charge Point and the Central System. A
// Central System is the CSMS side of the protocol. This module does at the
// protocol level what the spec says a Central System does, and nothing more:
// it answers the operations that a Charge Point initiates (OCPP 1.6,
// chapter 4), sends the operations that a Central System initiates
// (chapter 5), and keeps the protocol state that each Charge Point reports.
// Business answers, such as whether an idTag may charge, come from the CSMS
// that embeds the module. The module never invents them.
//
// # Bounded context
//
// OCPP 1.6 is its own bounded context. It shares no model with OCPP 2.0.1
// or OCPP 2.1. The names of packages, types and functions are the words of
// the OCPP 1.6 spec, so reading the code should feel like reading the spec.
//
// # Building blocks
//
// The module builds on three primitive libraries and one shared piece:
//
//   - github.com/evcorehq/ocpp16types: the types of chapter 7.
//   - github.com/evcorehq/ocpp16messages: the messages of chapter 6.
//   - github.com/evcorehq/ocpp16j: OCPP-J 1.6, the JSON encoding.
//   - github.com/evcorehq/ocppcore: the OCPP-J session mechanics, such as
//     the pending CALL of each direction and its timeout.
//
// The module holds no copy of a spec rule: each rule lives in the library of
// the spec part that states it.
//
// # Packages
//
// The domain packages hold the aggregates and their events. They import
// only the standard library and the primitive libraries:
//
//   - chargepoint: the Charge Point aggregate (Proposal).
//   - transaction: the transaction aggregate (Proposal).
//   - events: the event type and the events port.
//
// The ports and adapters:
//
//   - store: the repositories of the aggregates, a port.
//   - decider: the Decider, the port through which the CSMS gives business
//     answers.
//   - outbound: the Calls of the operations that the Central System
//     initiates (chapter 5), and the decoding of their answers.
//   - dispatch: the answers to the operations that a Charge Point initiates
//     (chapter 4), with the CallError of OCPP-J 1.6 and the
//     Decider fallback.
//   - memstore: an in-memory store, for tests and embedders.
//   - grpc/decider: the Decider client. It implements the decider port by
//     calling the DeciderService of the CSMS over gRPC.
//   - grpc/command: the Command server. It sends each command of the
//     CommandService to the Charge Point through a Caller.
//   - grpc/events: the Events server. It streams what the Charge Points
//     reported.
//   - grpc/data: the gRPC server of the Data API, empty until it is built.
//
// The module holds no SQL. The core of the evcore OCPP engine
// (github.com/evcorehq/ocpp) owns the one data model that every OCPP
// version shares, and implements the store port on PostgreSQL (ADR 0027 in
// evcorehq/ocpp). Used on its own, the module runs on memstore, or on an
// adapter that the embedder writes for the store port.
//
// # Errors
//
// The module never panics, logs or exits. Every fault is a returned error.
package ocpp16
