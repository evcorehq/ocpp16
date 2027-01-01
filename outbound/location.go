package outbound

import (
	"strings"

	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

// checkFileRequest is checkRequest for the messages of the Firmware Management
// profile, which name the location of a file.
func checkFileRequest(request any) error {
	switch message := request.(type) {
	case getdiagnostics.Req:
		return checkLocation(
			"location", message.Location(), "OCPP 1.6, section 6.25",
		)
	case updatefirmware.Req:
		return checkLocation(
			"location", message.Location(), "OCPP 1.6, section 6.55",
		)
	default:
		return nil
	}
}

// checkLocation refuses a location that is not a URI. field names the field
// that holds it, and source the section of the spec.
func checkLocation(field, location, source string) error {
	if !isURI(location) {
		return invalid(field + " must be a URI (" + source + ")")
	}

	return nil
}

// schemeCharacters are the characters of a URI scheme (RFC 3986, section 3.1),
// and schemeLetters the ones that it can begin with.
const (
	schemeLetters    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	schemeCharacters = schemeLetters + "0123456789+-."
)

// isURI reports whether text begins with the scheme of a URI and a colon. It
// checks no more, because the Charge Point reads the rest: an operator can
// have a server whose path or password is not escaped as RFC 3986 asks.
func isURI(text string) bool {
	scheme, _, found := strings.Cut(text, ":")

	return found && strings.TrimLeft(scheme, schemeLetters) != scheme &&
		strings.Trim(scheme, schemeCharacters) == ""
}
