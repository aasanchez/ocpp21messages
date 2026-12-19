package publishfirmware

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// PublishFirmwareRequest.
	requestSection = "Messages 1.60.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestRetriesMin is the smallest value of retries (integer, 0 <= val).
	requestRetriesMin = 0
	// requestRequestIdMin is the smallest value of requestId (integer, 0 <=
	// val).
	requestRequestIdMin = 0
	// requestRetryIntervalMin is the smallest value of retryInterval (integer,
	// 0 <= val).
	requestRetryIntervalMin = 0
)

// RequestFields holds the fields of a PublishFirmwareRequest message (section
// 1.60.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// Location is location, string[0..2000], 1..1. Spec: "Required. This
	// contains a string containing a URI pointing to a location from which to
	// retrieve the firmware."
	Location types.String2000
	// Retries is retries, integer, 0 <= val, 0..1. Spec: "Optional. This
	// specifies how many times Charging Station must retry to download the
	// firmware before giving up. If this field is not present, it is left to
	// Charging Station to decide how many times it wants to retry. If the value
	// is 0, it means: no retries."
	Retries *types.Integer
	// Checksum is checksum, identifierString[0..32], 1..1. Spec: "Required. The
	// MD5 checksum over the entire firmware file as a hexadecimal string of
	// length 32."
	Checksum types.IdentifierString32
	// RequestId is requestId, integer, 0 <= val, 1..1. Spec: "Required. The Id
	// of the request."
	RequestId types.Integer
	// RetryInterval is retryInterval, integer, 0 <= val, 0..1. Spec: "Optional.
	// The interval in seconds after which a retry may be attempted. If this
	// field is not present, it is left to Charging Station to decide how long
	// to wait between attempts."
	RetryInterval *types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 PublishFirmwareRequest message. Spec: "This contains
// the field definition of the PublishFirmwareRequest PDU sent by the CSMS to
// the Local Controller."
//
// Fields: location (string[0..2000], 1..1), retries (integer, 0 <= val, 0..1),
// checksum (identifierString[0..32], 1..1), requestId (integer, 0 <= val,
// 1..1), retryInterval (integer, 0 <= val, 0..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.60.1
// PublishFirmwareRequest.
type Request struct {
	location      types.String2000
	retries       *types.Integer
	checksum      types.IdentifierString32
	requestId     types.Integer
	retryInterval *types.Integer
	customData    *types.CustomDataType
}

// NewRequest returns the PublishFirmwareRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - retries: integer, 0 <= val.
//   - requestId: integer, 0 <= val.
//   - retryInterval: integer, 0 <= val.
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
		check.Integer(
			"requestId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.RequestId,
			requestRequestIdMin,
			math.MaxInt32,
		),
		check.OptionalInteger(
			"retryInterval",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.RetryInterval,
			requestRetryIntervalMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		location:      fields.Location,
		retries:       clone.Pointer(fields.Retries),
		checksum:      fields.Checksum,
		requestId:     fields.RequestId,
		retryInterval: clone.Pointer(fields.RetryInterval),
		customData:    clone.Pointer(fields.CustomData),
	}, nil
}

// Location returns location (section 1.60.1): "This contains a string
// containing a URI pointing to a location from which to retrieve the firmware."
func (r Request) Location() types.String2000 {
	return r.location
}

// Retries returns a copy of retries (section 1.60.1), or nil if the field is
// absent: "This specifies how many times Charging Station must retry to
// download the firmware before giving up. If this field is not present, it is
// left to Charging Station to decide how many times it wants to retry. If the
// value is 0, it means: no retries."
func (r Request) Retries() *types.Integer {
	return clone.Pointer(r.retries)
}

// Checksum returns checksum (section 1.60.1): "The MD5 checksum over the entire
// firmware file as a hexadecimal string of length 32."
func (r Request) Checksum() types.IdentifierString32 {
	return r.checksum
}

// RequestId returns requestId (section 1.60.1): "The Id of the request."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// RetryInterval returns a copy of retryInterval (section 1.60.1), or nil if the
// field is absent: "The interval in seconds after which a retry may be
// attempted. If this field is not present, it is left to Charging Station to
// decide how long to wait between attempts."
func (r Request) RetryInterval() *types.Integer {
	return clone.Pointer(r.retryInterval)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
