package outbound

import (
	"bytes"
	"encoding/asn1"
	"encoding/base64"
	"encoding/pem"
	"strings"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// certificateBlock is the type of a PEM block with a certificate.
	certificateBlock = "CERTIFICATE"
	// blockStart is the start of the first line of a PEM block.
	blockStart = "-----BEGIN "
	// noBytes is the length of an empty rest.
	noBytes = 0
)

// checkSecurityRequest is checkRequest for the messages of the Security
// Whitepaper.
func checkSecurityRequest(request any) error {
	switch message := request.(type) {
	case certificatesigned.Req:
		return checkCertificate("certificateChain", message.CertificateChain())
	case getlog.Req:
		return checkLocation("log.remoteLocation",
			message.Log().RemoteLocation(),
			"Security Whitepaper, section 6.14")
	case installcertificate.Req:
		return checkCertificate("certificate", message.Certificate())
	case signedupdatefirmware.Req:
		return checkFirmware(message.Firmware())
	default:
		return checkFileRequest(request)
	}
}

// checkFirmware refuses a firmware that the Charge Point cannot get or verify.
// The certificate and the signature are required, but their type allows an
// empty string. The Charge Point verifies their content (Security Whitepaper,
// L01.FR.04), so this checks only that the certificate is PEM encoded, and the
// signature base64 encoded.
func checkFirmware(firmware types.FirmwareType) error {
	switch {
	case !isURI(firmware.Location()):
		return checkLocation("firmware.location", firmware.Location(),
			"Security Whitepaper, section 6.9")
	case firmware.SigningCertificate() == "":
		return invalid("firmware.signingCertificate must not be empty " +
			"(Security Whitepaper, L01.FR.11)")
	case firmware.Signature() == "":
		return invalid("firmware.signature must not be empty " +
			"(Security Whitepaper, L01.FR.09)")
	case !isBase64(firmware.Signature()):
		return invalid("firmware.signature must be base64 encoded " +
			"(Security Whitepaper, section 6.9)")
	default:
		return checkCertificate(
			"firmware.signingCertificate", firmware.SigningCertificate(),
		)
	}
}

// isBase64 reports whether text is base64 encoded.
func isBase64(text string) bool {
	_, err := base64.StdEncoding.DecodeString(text)

	return err == nil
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
	// pem.Decode skips a block that it cannot read, so each line that begins
	// a block must give one.
	blocks := starts(text)
	if blocks == noBytes {
		return false
	}

	rest := []byte(text)

	for range blocks {
		var block *pem.Block

		block, rest = pem.Decode(rest)
		if block == nil || block.Type != certificateBlock ||
			!isSequence(block.Bytes) {
			return false
		}
	}

	return len(bytes.TrimSpace(rest)) == noBytes
}

// starts returns how many lines of text begin a PEM block. It counts an
// indented line too, which pem.Decode does not read.
func starts(text string) int {
	total := noBytes

	for line := range strings.Lines(text) {
		if strings.HasPrefix(strings.TrimSpace(line), blockStart) {
			total++
		}
	}

	return total
}

// isSequence reports whether der is one ASN.1 sequence, as a certificate is.
func isSequence(der []byte) bool {
	var value asn1.RawValue

	rest, err := asn1.Unmarshal(der, &value)

	return err == nil && len(rest) == noBytes &&
		value.Class == asn1.ClassUniversal &&
		value.Tag == asn1.TagSequence && value.IsCompound
}
