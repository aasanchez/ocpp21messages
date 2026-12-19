package cancelreservation

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// CancelReservationRequest.
	requestSection = "Messages 1.6.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestReservationIdMin is the smallest value of reservationId (integer,
	// 0 <= val).
	requestReservationIdMin = 0
)

// RequestFields holds the fields of a CancelReservationRequest message (section
// 1.6.1). Build each field with its constructor in ocpp21types. Set an optional
// field to nil to leave it absent.
type RequestFields struct {
	// ReservationId is reservationId, integer, 0 <= val, 1..1. Spec: "Required.
	// Id of the reservation to cancel."
	ReservationId types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 CancelReservationRequest message. Spec: "This
// contains the field definition of the CancelReservationRequest PDU sent by the
// CSMS to the Charging Station."
//
// Fields: reservationId (integer, 0 <= val, 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.6.1
// CancelReservationRequest.
type Request struct {
	reservationId types.Integer
	customData    *types.CustomDataType
}

// NewRequest returns the CancelReservationRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - reservationId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"reservationId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.ReservationId,
			requestReservationIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		reservationId: fields.ReservationId,
		customData:    clone.Pointer(fields.CustomData),
	}, nil
}

// ReservationId returns reservationId (section 1.6.1): "Id of the reservation
// to cancel."
func (r Request) ReservationId() types.Integer {
	return r.reservationId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
