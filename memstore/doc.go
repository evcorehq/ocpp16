// Package memstore is an in-memory store for the OCPP 1.6 engine.
//
// It implements the repositories of package store in memory, for tests and
// for projects that embed the engine without a database (decision D8 of the
// engine plan). A [Store] is safe for use by many goroutines at once. Its
// data ends with the process.
//
// Saved events are kept in order in an outbox, which [Store.Events]
// returns.
package memstore
