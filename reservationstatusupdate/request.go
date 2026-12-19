package reservationstatusupdate

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// ReservationStatusUpdateRequest.
	requestSection = "Messages 1.68.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestReservationIdMin is the smallest value of reservationId (integer,
	// 0 <= val).
	requestReservationIdMin = 0
	// requestReservationUpdateStatusRule is the description of
	// reservationUpdateStatus in section 1.68.1.
	requestReservationUpdateStatusRule = "Required. The updated reservation " +
		"status."
)

// RequestFields holds the fields of a ReservationStatusUpdateRequest message
// (section 1.68.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// ReservationId is reservationId, integer, 0 <= val, 1..1. Spec: "Required.
	// The ID of the reservation."
	ReservationId types.Integer
	// ReservationUpdateStatus is reservationUpdateStatus,
	// [types.ReservationUpdateStatusEnumType], 1..1. Spec: "Required. The
	// updated reservation status."
	ReservationUpdateStatus types.ReservationUpdateStatusEnumType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ReservationStatusUpdateRequest message. Spec: "This
// contains the field definition of the ReservationStatusUpdateRequest PDU sent
// by the Charging Station to the CSMS."
//
// Fields: reservationId (integer, 0 <= val, 1..1), reservationUpdateStatus
// ([types.ReservationUpdateStatusEnumType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.68.1
// ReservationStatusUpdateRequest.
type Request struct {
	reservationId           types.Integer
	reservationUpdateStatus types.ReservationUpdateStatusEnumType
	customData              *types.CustomDataType
}

// NewRequest returns the ReservationStatusUpdateRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - reservationId: integer, 0 <= val.
//   - reservationUpdateStatus: required, and a value of
//     [types.ReservationUpdateStatusEnumType] (section 3.88). The empty string
//     wraps [types.ErrEmptyValue].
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
		check.RequiredEnum(
			"reservationUpdateStatus",
			"ReservationUpdateStatusEnumType",
			fields.ReservationUpdateStatus,
			requestReservationUpdateStatusRule,
			requestSection,
			"Enumerations 3.88",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		reservationId:           fields.ReservationId,
		reservationUpdateStatus: fields.ReservationUpdateStatus,
		customData:              clone.Pointer(fields.CustomData),
	}, nil
}

// ReservationId returns reservationId (section 1.68.1): "The ID of the
// reservation."
func (r Request) ReservationId() types.Integer {
	return r.reservationId
}

// ReservationUpdateStatus returns reservationUpdateStatus (section 1.68.1):
// "The updated reservation status."
func (r Request) ReservationUpdateStatus() types.ReservationUpdateStatusEnumType {
	return r.reservationUpdateStatus
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
