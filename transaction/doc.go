// Package transaction holds the transaction aggregate of the OCPP 1.6
// engine.
//
// A transaction is the part of the charging process that the Charge Point
// reports with StartTransaction (OCPP 1.6, section 4.8) and
// StopTransaction (section 4.10). Section 3.6 explains how it relates to
// the energy transfer period. The Central System gives each transaction its
// transactionId in StartTransaction.conf.
//
// Proposal: the aggregate holds, keyed by the Charge Point identity and the
// transactionId:
//
//   - the StartTransaction.req and the StartTransaction.conf, with the
//     transactionId and the idTagInfo that the Central System gave
//     ([Start]);
//   - every MeterValue of the MeterValues.req of the transaction, as
//     reported (section 4.7, [Transaction.RecordMeterValues]);
//   - the StopTransaction.req, with its transactionData (section 4.10,
//     [Transaction.Stop]).
//
// It stores the idTag and the idTagInfo as reported protocol state, never
// as an authorization list: whether an idTag may charge is a business
// answer of the CSMS.
//
// The store gives each new transaction its transactionId
// (store.Transactions.NextTransactionId). A message with a transactionId
// the Central System never gave, such as -1 (errata v4.0, item 3.18),
// finds no transaction: the dispatch answers it as if the transactionId
// were valid, and records its meter values on the Charge Point.
//
// [Value] reads a sampled value as a decimal (section 7.43). The aggregate
// keeps the value as reported, so nothing is lost when it is not a number.
//
// The event names start with "Transaction".
//
// The package imports only the standard library, the OCPP 1.6 primitive
// libraries and the other domain packages of this module.
package transaction
