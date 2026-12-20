// Package chargepoint holds the Charge Point aggregate of the OCPP 1.6
// engine.
//
// OCPP 1.6 calls the station a Charge Point (section 1). This package keeps
// the protocol state that a Charge Point reports to the Central System, and
// nothing that belongs to a CSMS, such as its owner or its location.
//
// Proposal: the aggregate holds the Charge Point identity, its registration
// status (section 7.38) and the facts of its last BootNotification
// (section 4.2). Other protocol state, such as the status of each connector,
// comes in later milestones.
//
// The package imports only the standard library and the OCPP 1.6 primitive
// libraries.
package chargepoint
