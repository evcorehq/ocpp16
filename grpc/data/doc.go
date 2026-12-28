// Package data serves the Data API of OCPP 1.6 over gRPC: the DataService of
// github.com/evcorehq/ocppapi/ocpp16/data.
//
// [Server] reads the state that the engine stored through the [Reader] port,
// and changes nothing. GetChargePoint gives the last BootNotification, and
// the last StatusNotification and meter value of each connector.
// GetTransaction gives one transaction with its meter values, and
// ListTransactions the transactions of a Charge Point, the highest
// transactionId first.
//
// Package memstore implements the port in memory. The core of the evcore OCPP
// engine (github.com/evcorehq/ocpp) implements it on PostgreSQL. An embedder
// that does not use gRPC does not import this package.
package data
