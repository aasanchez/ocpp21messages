package bootnotification

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// BootNotificationRequest.
	requestSection = "Messages 1.5.1"
	// requestReasonRule is the description of reason in section 1.5.1.
	requestReasonRule = "Required. This contains the reason for sending this " +
		"message to the CSMS."
)

// RequestFields holds the fields of a BootNotificationRequest message (section
// 1.5.1). Build each field with its constructor in ocpp21types. Set an optional
// field to nil to leave it absent.
type RequestFields struct {
	// Reason is reason, [types.BootReasonEnumType], 1..1. Spec: "Required. This
	// contains the reason for sending this message to the CSMS."
	Reason types.BootReasonEnumType
	// ChargingStation is chargingStation, [types.ChargingStationType], 1..1.
	// Spec: "Required. Identifies the Charging Station"
	ChargingStation types.ChargingStationType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 BootNotificationRequest message. Spec: "This contains
// the field definition of the BootNotificationRequest PDU sent by the Charging
// Station to the CSMS."
//
// Fields: reason ([types.BootReasonEnumType], 1..1), chargingStation
// ([types.ChargingStationType], 1..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.5.1
// BootNotificationRequest.
type Request struct {
	reason          types.BootReasonEnumType
	chargingStation types.ChargingStationType
	customData      *types.CustomDataType
}

// NewRequest returns the BootNotificationRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - reason: required, and a value of [types.BootReasonEnumType] (section
//     3.6). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"reason",
			"BootReasonEnumType",
			fields.Reason,
			requestReasonRule,
			requestSection,
			"Enumerations 3.6",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		reason:          fields.Reason,
		chargingStation: fields.ChargingStation,
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// Reason returns reason (section 1.5.1): "This contains the reason for sending
// this message to the CSMS."
func (r Request) Reason() types.BootReasonEnumType {
	return r.reason
}

// ChargingStation returns chargingStation (section 1.5.1): "Identifies the
// Charging Station"
func (r Request) ChargingStation() types.ChargingStationType {
	return r.chargingStation
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
