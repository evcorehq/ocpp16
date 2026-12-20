// Package store holds the store ports of the OCPP 1.6 engine.
//
// The engine holds no state in memory between messages: it loads an
// aggregate, applies the spec rules and saves it. This package defines the
// repositories that load and save each aggregate. Adapters implement them:
// package memstore in memory, package postgres in PostgreSQL.
//
// Proposal: a save writes the aggregate and its events in one atomic step.
// The events go to an outbox, and package events carries them out of the
// engine. This is the write side of CQRS. The read models of the Data API
// come in a later milestone.
package store
