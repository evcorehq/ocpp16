package transaction

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// ErrSignedData is returned by [Value] for a sampled value in the format
// SignedData, which is not a number (OCPP 1.6, section 7.49).
var ErrSignedData = errors.New("transaction: sampled value is signed data")

// Value returns the number of a sampled value as a decimal.
//
// Section 7.43 gives value as "Value as a “Raw” (decimal) number or
// “SignedData”". The format is Raw when it is absent (section 7.43,
// "Default = 'Raw'"). Value returns [ErrSignedData] for the format
// SignedData, and the error of types.NewDecimal when a Raw value is not a
// decimal number.
//
// The store keeps every sampled value as reported. Value only reads it, so
// a value that is not a decimal is never lost.
func Value(sampled types.SampledValue) (types.Decimal, error) {
	format := sampled.Format()
	if format != nil && *format == types.ValueFormatSignedData {
		return types.Decimal{}, ErrSignedData
	}

	value, err := types.NewDecimal(sampled.Value())
	if err != nil {
		return types.Decimal{}, fmt.Errorf(
			"transaction: sampled value %q: %w",
			sampled.Value(),
			err,
		)
	}

	return value, nil
}
