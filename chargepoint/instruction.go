package chargepoint

import (
	"slices"

	"github.com/evcorehq/ocpp16j"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// maxInstructions bounds the instructions that a ChargePoint keeps. The
	// Central System has one CALL in flight, so only instructions that got no
	// answer add up.
	maxInstructions = 64
	// first is the index of the oldest instruction, one the length of one
	// instruction in a slice, and noIndex what slices.IndexFunc returns when it
	// finds none.
	first   = 0
	one     = 1
	noIndex = -1
)

// Message is what decides whether a pending Charge Point may send a message.
type Message struct {
	// ConnectorId is the connector that the message is about. It is nil when
	// the message does not name one. In an [Instruction], nil stands for "all
	// allowed connectorId values" (OCPP 1.6, section 5.17).
	ConnectorId *int32 `json:"connectorId,omitempty"`
	// Action is the Action of the message.
	Action ocpp16j.Action `json:"action"`
}

// covers reports whether an instruction for m lets the Charge Point send the
// other message.
func (m Message) covers(other Message) bool {
	return m.Action == other.Action &&
		(m.ConnectorId == nil || other.ConnectorId == nil ||
			*m.ConnectorId == *other.ConnectorId)
}

// Instruction is a message that the Central System told the Charge Point to
// send before or while its registration status is Pending (OCPP 1.6, section
// 4.2). A ChargePoint keeps it from the CALL of the Central System until the
// Charge Point sent the message. A store can keep it as JSON.
type Instruction struct {
	// Message is the message that the CALL asks for.
	Message

	// MessageId is the message ID of the CALL that asks for the message.
	MessageId string `json:"messageId"`
	// Once is true when the CALL asks for one message, such as a Heartbeat.
	// It is false when it can ask for more, such as the MeterValues of every
	// connector.
	Once bool `json:"once"`
	// Accepted is true once the Charge Point answered that it will send the
	// message.
	Accepted bool `json:"accepted"`
	// Done holds the connectors whose message came, when the CALL asks for one
	// message of every connector. Connector 0 is the Charge Point itself.
	Done []int32 `json:"done,omitempty"`
}

// clone returns a copy that shares no value with i.
func (i Instruction) clone() Instruction {
	i.ConnectorId = cloned(i.ConnectorId)
	i.Done = slices.Clone(i.Done)

	return i
}

// Trigger returns the Charge Point after the Central System told it to send a
// message. The registration status can still become Pending while the CALL is
// under way, so an instruction counts in every status but Rejected, in which
// Trigger returns c unchanged. The Charge Point may send the message once it
// accepted the instruction: see [ChargePoint.Accept]. An instruction that got
// no answer ends when another CALL has its message ID, for example on a new
// connection.
func (c ChargePoint) Trigger(instruction Instruction) ChargePoint {
	if c.registrationStatus == types.RegistrationStatusRejected {
		return c
	}

	kept := slices.DeleteFunc(
		slices.Clone(c.triggered), awaits(instruction.MessageId),
	)
	if len(kept) >= maxInstructions {
		// What the station accepted goes last.
		oldest := max(slices.IndexFunc(kept, isUnanswered), first)
		kept = slices.Delete(kept, oldest, oldest+one)
	}

	kept = append(kept, instruction.clone())
	c.triggered = kept

	return c
}

// cloned returns a pointer to a copy of the value, or nil when there is none.
func cloned(value *int32) *int32 {
	if value == nil {
		return nil
	}

	return new(*value)
}

// isUnanswered reports whether an instruction has no answer yet.
func isUnanswered(kept Instruction) bool {
	return !kept.Accepted
}

// Triggered returns the instructions that the Charge Point has not completed,
// in the order of [ChargePoint.Trigger].
func (c ChargePoint) Triggered() []Instruction {
	triggered := slices.Clone(c.triggered)
	for index, instruction := range triggered {
		triggered[index] = instruction.clone()
	}

	return triggered
}

// Accept returns the Charge Point after it accepted the CALL with the message
// ID, and whether that changed it. It may send the message of the instruction
// from now on.
func (c ChargePoint) Accept(messageId string) (ChargePoint, bool) {
	index := slices.IndexFunc(c.triggered, awaits(messageId))
	if index == noIndex {
		return c, false
	}

	c.triggered = slices.Clone(c.triggered)
	c.triggered[index].Accepted = true

	return c, true
}

// Refuse returns the Charge Point after it did not accept the CALL with the
// message ID, and whether that changed it. The instruction is over.
func (c ChargePoint) Refuse(messageId string) (ChargePoint, bool) {
	return c.without(awaits(messageId))
}

// Sent returns the Charge Point after it sent the message, and whether that
// changed it. It ends the oldest instruction for one such message that the
// Charge Point accepted.
//
// An instruction for every connector lets each of them send one message, also
// when the status becomes Pending after the first one. An accepted Charge Point
// needs no instruction to send, so its first message ends the instruction. It
// then does not count in a later Pending (section 4.2). Before the first boot,
// only a message that names no connector does so.
func (c ChargePoint) Sent(message Message) (ChargePoint, bool) {
	ended, changed := c.without(func(kept Instruction) bool {
		return kept.allows(message) && c.ends(kept, message)
	})
	if changed || message.ConnectorId == nil {
		return ended, changed
	}

	index := slices.IndexFunc(c.triggered, func(kept Instruction) bool {
		return kept.allows(message)
	})
	if index == noIndex {
		return c, false
	}

	instruction := c.triggered[index].clone()
	instruction.Done = append(instruction.Done, *message.ConnectorId)

	c.triggered = slices.Clone(c.triggered)
	c.triggered[index] = instruction

	return c, true
}

// ends reports whether the message completes the instruction.
func (c ChargePoint) ends(kept Instruction, message Message) bool {
	return kept.Once ||
		c.registrationStatus == types.RegistrationStatusAccepted ||
		message.ConnectorId == nil &&
			c.registrationStatus != types.RegistrationStatusPending
}

// without returns c without the oldest instruction that matches, and whether
// there was one.
func (c ChargePoint) without(
	matches func(Instruction) bool,
) (ChargePoint, bool) {
	index := slices.IndexFunc(c.triggered, matches)
	if index == noIndex {
		return c, false
	}

	c.triggered = slices.Delete(
		slices.Clone(c.triggered), index, index+one,
	)

	return c, true
}

// awaits returns a test for the instruction of the CALL with the message ID
// that has no answer yet.
func awaits(messageId string) func(Instruction) bool {
	return func(kept Instruction) bool {
		return kept.MessageId == messageId && !kept.Accepted
	}
}

// instructed reports whether the Charge Point accepted an instruction to send
// the message.
func (c ChargePoint) instructed(message Message) bool {
	return slices.ContainsFunc(c.triggered, func(kept Instruction) bool {
		return kept.allows(message)
	})
}

// allows reports whether the Charge Point accepted the instruction and may send
// the message for it: no message of the same connector came yet.
func (i Instruction) allows(message Message) bool {
	return i.Accepted && i.covers(message) && (message.ConnectorId == nil ||
		!slices.Contains(i.Done, *message.ConnectorId))
}
