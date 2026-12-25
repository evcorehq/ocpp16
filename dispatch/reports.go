package dispatch

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/logstatusnotification"
	"github.com/evcorehq/ocpp16messages/securityeventnotification"
	"github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
)

// reportHandlers returns the handler of each Action that only reports: the
// Central System saves the message as one event, and the answer has no
// fields.
//
//   - DiagnosticsStatusNotification and FirmwareStatusNotification: OCPP 1.6,
//     sections 4.4 and 4.5.
//   - LogStatusNotification, SecurityEventNotification and
//     SignedFirmwareStatusNotification: OCPP 1.6 Security Whitepaper, use
//     cases N01, A04 and L01.
func reportHandlers() map[ocpp16j.Action]handler {
	return map[ocpp16j.Action]handler{
		ocpp16j.ActionDiagnosticsStatusNotification: handleReport(
			ocpp16j.ActionDiagnosticsStatusNotification,
			diagnosticsStatusReported,
			diagnosticsstatusnotification.NewConf(),
		),
		ocpp16j.ActionFirmwareStatusNotification: handleReport(
			ocpp16j.ActionFirmwareStatusNotification,
			firmwareStatusReported,
			firmwarestatusnotification.NewConf(),
		),
		ocpp16j.ActionLogStatusNotification: handleReport(
			ocpp16j.ActionLogStatusNotification,
			logStatusReported,
			logstatusnotification.NewConf(),
		),
		ocpp16j.ActionSecurityEventNotification: handleReport(
			ocpp16j.ActionSecurityEventNotification,
			securityEventReported,
			securityeventnotification.NewConf(),
		),
		ocpp16j.ActionSignedFirmwareStatusNotification: handleReport(
			ocpp16j.ActionSignedFirmwareStatusNotification,
			signedFirmwareStatusReported,
			signedfirmwarestatusnotification.NewConf(),
		),
	}
}

// handleReport returns the handler of an Action that only reports. It saves
// the event that newEvent makes of the request, and answers conf.
func handleReport[R, C ocpp16j.Payload, E events.Event](
	action ocpp16j.Action,
	newEvent func(chargepoint.Identity, R) E,
	conf C,
) handler {
	return func(
		ctx context.Context,
		dispatcher *Dispatcher,
		identity chargepoint.Identity,
		payload json.RawMessage,
	) (json.RawMessage, error) {
		request, err := ocpp16j.DecodePayload[R](payload)
		if err != nil {
			return nil, fmt.Errorf("dispatch: %s.req: %w", action, err)
		}

		err = dispatcher.recordReport(
			ctx, identity, newEvent(identity, request),
		)
		if err != nil {
			return nil, err
		}

		return encode(conf)
	}
}

func diagnosticsStatusReported(
	identity chargepoint.Identity,
	request diagnosticsstatusnotification.Req,
) chargepoint.DiagnosticsStatusReported {
	return chargepoint.DiagnosticsStatusReported{
		Identity: identity, Request: request,
	}
}

func firmwareStatusReported(
	identity chargepoint.Identity,
	request firmwarestatusnotification.Req,
) chargepoint.FirmwareStatusReported {
	return chargepoint.FirmwareStatusReported{
		Identity: identity, Request: request,
	}
}

func logStatusReported(
	identity chargepoint.Identity,
	request logstatusnotification.Req,
) chargepoint.LogStatusReported {
	return chargepoint.LogStatusReported{
		Identity: identity, Request: request,
	}
}

func securityEventReported(
	identity chargepoint.Identity,
	request securityeventnotification.Req,
) chargepoint.SecurityEventReported {
	return chargepoint.SecurityEventReported{
		Identity: identity, Request: request,
	}
}

func signedFirmwareStatusReported(
	identity chargepoint.Identity,
	request signedfirmwarestatusnotification.Req,
) chargepoint.SignedFirmwareStatusReported {
	return chargepoint.SignedFirmwareStatusReported{
		Identity: identity, Request: request,
	}
}
