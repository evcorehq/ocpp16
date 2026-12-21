// Package memstore is an in-memory store for the OCPP 1.6 engine.
//
// It implements the repositories of package store in memory, for tests and
// for projects that embed the engine without a database (decision D8 of the
// engine plan). A [Store] is safe for use by many goroutines at once. Its
// data ends with the process.
//
// The store compares Charge Point identities without regard to case:
// "CP001" and "cp001" are the same Charge Point.
//
// Saved events are kept in order in an outbox, which [Store.Events]
// returns.
package memstore
