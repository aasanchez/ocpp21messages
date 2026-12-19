package adjustperiodiceventstream

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// AdjustPeriodicEventStreamRequest.
	requestSection = "Messages 1.1.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestIdMin is the smallest value of id (integer, 0 <= val).
	requestIdMin = 0
)

// RequestFields holds the fields of an AdjustPeriodicEventStreamRequest message
// (section 1.1.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// Id is id, integer, 0 <= val, 1..1. Spec: "Required."
	Id types.Integer
	// Params is params, [types.PeriodicEventStreamParamsType], 1..1. Spec:
	// "Required. Updated rate of sending data"
	Params types.PeriodicEventStreamParamsType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 AdjustPeriodicEventStreamRequest message.
//
// Fields: id (integer, 0 <= val, 1..1), params
// ([types.PeriodicEventStreamParamsType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.1.1
// AdjustPeriodicEventStreamRequest.
type Request struct {
	id         types.Integer
	params     types.PeriodicEventStreamParamsType
	customData *types.CustomDataType
}

// NewRequest returns the AdjustPeriodicEventStreamRequest message with the
// given fields. It returns an error that joins one [*types.ValidationError] for
// each rule that fails (see [types.ValidationErrors]), and then the zero
// Request. Each Field is the path of the field in the message. The rules:
//   - id: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"id",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.Id,
			requestIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		id:         fields.Id,
		params:     fields.Params,
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Id returns id (section 1.1.1).
func (r Request) Id() types.Integer {
	return r.id
}

// Params returns params (section 1.1.1): "Updated rate of sending data"
func (r Request) Params() types.PeriodicEventStreamParamsType {
	return r.params
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
