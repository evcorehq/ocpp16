// Package store holds the store ports of the OCPP 1.6 engine.
//
// The engine holds no state in memory between messages: it loads an aggregate,
// applies the spec rules and saves it. This package defines the repositories
// that load and save each aggregate. Adapters implement them: package memstore
// in memory. The core of the evcore OCPP engine (github.com/evcorehq/ocpp)
// implements them on PostgreSQL, on the data model that every OCPP version
// shares ([ADR 0027] in evcorehq/ocpp).
//
// Proposal: a save writes the aggregate and its events in one atomic step. The
// events go to an outbox, and package events carries them out of the engine.
// This is the write side of CQRS. The Data API of evcorehq/ocpp reads through a
// port of its own.
//
// [ADR 0027]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0027-shared-data-model.md
package store
