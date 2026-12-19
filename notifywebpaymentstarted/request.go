package notifywebpaymentstarted

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyWebPaymentStartedRequest.
	requestSection = "Messages 1.58.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
)

// RequestFields holds the fields of a NotifyWebPaymentStartedRequest message
// (section 1.58.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// EvseId is evseId, integer, 0 <= val, 1..1. Spec: "Required. EVSE id for
	// which transaction is requested."
	EvseId types.Integer
	// Timeout is timeout, integer, 1..1. Spec: "Required. Timeout value in
	// seconds after which no result of web payment process (e.g. QR code
	// scanning) is to be expected anymore."
	Timeout types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyWebPaymentStartedRequest message.
//
// Fields: evseId (integer, 0 <= val, 1..1), timeout (integer, 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.58.1
// NotifyWebPaymentStartedRequest.
type Request struct {
	evseId     types.Integer
	timeout    types.Integer
	customData *types.CustomDataType
}

// NewRequest returns the NotifyWebPaymentStartedRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"evseId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		evseId:     fields.EvseId,
		timeout:    fields.Timeout,
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// EvseId returns evseId (section 1.58.1): "EVSE id for which transaction is
// requested."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// Timeout returns timeout (section 1.58.1): "Timeout value in seconds after
// which no result of web payment process (e.g. QR code scanning) is to be
// expected anymore."
func (r Request) Timeout() types.Integer {
	return r.timeout
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
