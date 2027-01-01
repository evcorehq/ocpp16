package outbound

import (
	"bytes"
	"encoding/asn1"
	"encoding/pem"
	"strings"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// certificateBlock is the type of a PEM block with a certificate.
	certificateBlock = "CERTIFICATE"
	// blockStart is a new line, and then the start of a PEM block.
	blockStart = "\n-----BEGIN "
	// noBytes is the length of an empty rest.
	noBytes = 0
)

// checkSecurityRequest is checkRequest for the messages of the Security
// Whitepaper.
func checkSecurityRequest(request any) error {
	switch message := request.(type) {
	case certificatesigned.Req:
		return checkCertificate("certificateChain", message.CertificateChain())
	case installcertificate.Req:
		return checkCertificate("certificate", message.Certificate())
	case signedupdatefirmware.Req:
		return checkFirmware(message.Firmware())
	default:
		return nil
	}
}

// checkFirmware refuses a firmware that the Charge Point cannot verify. Both
// fields are required, but their type allows an empty string. The Charge Point
// verifies their content (Security Whitepaper, L01.FR.04), so this checks only
// that the certificate is PEM encoded.
func checkFirmware(firmware types.FirmwareType) error {
	switch {
	case firmware.SigningCertificate() == "":
		return invalid("firmware.signingCertificate must not be empty " +
			"(Security Whitepaper, L01.FR.11)")
	case firmware.Signature() == "":
		return invalid("firmware.signature must not be empty " +
			"(Security Whitepaper, L01.FR.09)")
	default:
		return checkCertificate(
			"firmware.signingCertificate", firmware.SigningCertificate(),
		)
	}
}

// checkCertificate refuses a certificate that is not PEM encoded. field names
// the field that holds it.
func checkCertificate(field, text string) error {
	if !isPEM(text) {
		return invalid(field + " must be PEM encoded " +
			"(Security Whitepaper, A00.FR.507)")
	}

	return nil
}

// isPEM reports whether text has one or more certificates in PEM format, and no
// other block. It reads no field of a certificate, because Go does not know
// each curve that the spec allows. The Charge Point verifies them.
func isPEM(text string) bool {
	// pem.Decode skips a block that it cannot read, so each start of a line
	// that begins a block must give one.
	starts := strings.Count("\n"+text, blockStart)
	if starts == noBytes {
		return false
	}

	rest := []byte(text)

	for range starts {
		var block *pem.Block

		block, rest = pem.Decode(rest)
		if block == nil || block.Type != certificateBlock ||
			!isSequence(block.Bytes) {
			return false
		}
	}

	return len(bytes.TrimSpace(rest)) == noBytes
}

// isSequence reports whether der is one ASN.1 sequence, as a certificate is.
func isSequence(der []byte) bool {
	var value asn1.RawValue

	rest, err := asn1.Unmarshal(der, &value)

	return err == nil && len(rest) == noBytes &&
		value.Class == asn1.ClassUniversal &&
		value.Tag == asn1.TagSequence && value.IsCompound
}
