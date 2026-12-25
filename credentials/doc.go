// Package credentials follows the changes of the password and of the
// security profile of a Charge Point that the Central System makes over OCPP
// (OCPP 1.6 Security Whitepaper, use cases A01 and A05).
//
// The Central System makes both with ChangeConfiguration.req, on the
// configuration keys AuthorizationKey and SecurityProfile. The Central System
// and the Charge Point must then agree on which password is right, also when
// an answer is lost. So a change has two steps:
//
//  1. [Caller] stores the change in the [Store], under the message ID of the
//     CALL, and only then sends the CALL.
//  2. [Answered] reads the answer. Accepted ends the change with
//     Store.Accept, and a refusal with Store.Discard.
//
// Until the second step the change is open: the Charge Point may use the old
// or the new password. RebootRequired and no answer at all leave it open. The
// connection of the Charge Point then shows which password it has.
//
// The package keeps only a hash of a password (A01.FR.08), and never puts a
// password in an error (A01.FR.09).
package credentials
