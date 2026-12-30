package dispatch

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/decider"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/signcertificate"
	types "github.com/evcorehq/ocpp16types"
)

// handleSignCertificate answers a SignCertificate.req with the status of the
// Decider (OCPP 1.6 Security Whitepaper, use cases A02 and A03). Without an
// answer the Central System cannot get the certificate signed, so it answers
// Rejected (A02.FR.12; ADR 0017).
//
// The engine signs nothing and stores nothing: the Certificate Signing
// Request goes to the CSMS, which sends the signed certificate with
// CertificateSigned.
func handleSignCertificate(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[signcertificate.Req](payload)
	if err != nil {
		return nil, fmt.Errorf("dispatch: SignCertificate.req: %w", err)
	}

	conf, fault := decide(ctx, dispatcher,
		func(ctx context.Context, csms decider.Decider) (
			signcertificate.Conf, error,
		) {
			return csms.SignCertificate(ctx, identity, request)
		},
	)
	if fault == nil {
		var encoded json.RawMessage

		encoded, fault = encode(conf)
		if fault == nil {
			return encoded, nil
		}
	}

	conf, err = signcertificate.NewConf(signcertificate.ConfFields{
		Status: types.GenericStatusEnumTypeRejected,
	})
	if err != nil {
		return nil, fmt.Errorf("dispatch: SignCertificate.conf: %w", err)
	}

	encoded, err := encode(conf)
	if err != nil {
		return nil, err
	}

	return encoded, faultOf(ocpp16j.ActionSignCertificate, fault)
}
