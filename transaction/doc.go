// Package transaction holds the transaction aggregate of the OCPP 1.6
// engine.
//
// A transaction is the part of the charging process that the Charge Point
// reports with StartTransaction (OCPP 1.6, section 4.8) and
// StopTransaction (section 4.10). Section 3.6 explains how it relates to
// the energy transfer period. The Central System gives each transaction its
// transactionId in StartTransaction.conf.
//
// Proposal: the aggregate holds what the Charge Point reported in
// StartTransaction.req and StopTransaction.req, keyed by the Charge Point
// identity and the transactionId. It stores the idTag of the transaction as
// reported protocol state, never as an authorization list: whether an idTag
// may charge is a business answer of the CSMS.
//
// The package imports only the standard library, the OCPP 1.6 primitive
// libraries and the other domain packages of this module.
package transaction
