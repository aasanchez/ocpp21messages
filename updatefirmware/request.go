package updatefirmware

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// UpdateFirmwareRequest.
	requestSection = "Messages 1.89.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestRetriesMin is the smallest value of retries (integer, 0 <= val).
	requestRetriesMin = 0
)

// RequestFields holds the fields of an UpdateFirmwareRequest message (section
// 1.89.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// Retries is retries, integer, 0 <= val, 0..1. Spec: "Optional. This
	// specifies how many times Charging Station must retry to download the
	// firmware before giving up. If this field is not present, it is left to
	// Charging Station to decide how many times it wants to retry. If the value
	// is 0, it means: no retries."
	Retries *types.Integer
	// RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The
	// interval in seconds after which a retry may be attempted. If this field
	// is not present, it is left to Charging Station to decide how long to wait
	// between attempts."
	RetryInterval *types.Integer
	// RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this
	// request"
	RequestId types.Integer
	// Firmware is firmware, [types.FirmwareType], 1..1. Spec: "Required.
	// Specifies the firmware to be updated on the Charging Station."
	Firmware types.FirmwareType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 UpdateFirmwareRequest message. Spec: "This contains
// the field definition of the UpdateFirmwareRequest PDU sent by the CSMS to the
// Charging Station."
//
// Fields: retries (integer, 0 <= val, 0..1), retryInterval (integer, 0..1),
// requestId (integer, 1..1), firmware ([types.FirmwareType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.89.1
// UpdateFirmwareRequest.
type Request struct {
	retries       *types.Integer
	retryInterval *types.Integer
	requestId     types.Integer
	firmware      types.FirmwareType
	customData    *types.CustomDataType
}

// NewRequest returns the UpdateFirmwareRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - retries: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.OptionalInteger(
			"retries",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.Retries,
			requestRetriesMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		retries:       clone.Pointer(fields.Retries),
		retryInterval: clone.Pointer(fields.RetryInterval),
		requestId:     fields.RequestId,
		firmware:      fields.Firmware,
		customData:    clone.Pointer(fields.CustomData),
	}, nil
}

// Retries returns a copy of retries (section 1.89.1), or nil if the field is
// absent: "This specifies how many times Charging Station must retry to
// download the firmware before giving up. If this field is not present, it is
// left to Charging Station to decide how many times it wants to retry. If the
// value is 0, it means: no retries."
func (r Request) Retries() *types.Integer {
	return clone.Pointer(r.retries)
}

// RetryInterval returns a copy of retryInterval (section 1.89.1), or nil if the
// field is absent: "The interval in seconds after which a retry may be
// attempted. If this field is not present, it is left to Charging Station to
// decide how long to wait between attempts."
func (r Request) RetryInterval() *types.Integer {
	return clone.Pointer(r.retryInterval)
}

// RequestId returns requestId (section 1.89.1): "The Id of this request"
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// Firmware returns firmware (section 1.89.1): "Specifies the firmware to be
// updated on the Charging Station."
func (r Request) Firmware() types.FirmwareType {
	return r.firmware
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
