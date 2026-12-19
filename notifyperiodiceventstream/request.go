package notifyperiodiceventstream

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// messageSection is the section of Part 2 that defines
	// NotifyPeriodicEventStream.
	messageSection = "Messages 1.54"
	// messageNonNegativeType is an integer field type as the spec writes it.
	messageNonNegativeType = "integer, 0 <= val"
	// messageNonNegativeRule is the range of a messageNonNegativeType field.
	messageNonNegativeRule = "0 <= val"
	// messageIdMin is the smallest value of id (integer, 0 <= val).
	messageIdMin = 0
	// messagePendingMin is the smallest value of pending (integer, 0 <= val).
	messagePendingMin = 0
	// messageDataMinItems is the least number of items of data (1..*).
	messageDataMinItems = 1
	// messageDataMaxItems is the largest number of items of data (1..*); 0
	// means no maximum.
	messageDataMaxItems = 0
	// messageDataRule is the description of data in section 1.54.
	messageDataRule = "Required. Variable part of stream data"
)

// RequestFields holds the fields of a NotifyPeriodicEventStream message
// (section 1.54). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// Id is id, integer, 0 <= val, 1..1. Spec: "Required. Id of stream."
	Id types.Integer
	// Pending is pending, integer, 0 <= val, 1..1. Spec: "Required. Number of
	// data elements still pending to be sent."
	Pending types.Integer
	// Basetime is basetime, dateTime, 1..1. Spec: "Required. Base timestamp to
	// add to time offset of values."
	Basetime types.DateTime
	// Data is data, [types.StreamDataElementType], 1..*. Spec: "Required.
	// Variable part of stream data"
	Data []types.StreamDataElementType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyPeriodicEventStream message. Spec: "This is a
// message of messageType SEND. It does not have a response."
//
// Fields: id (integer, 0 <= val, 1..1), pending (integer, 0 <= val, 1..1),
// basetime (dateTime, 1..1), data ([types.StreamDataElementType], 1..*),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.54
// NotifyPeriodicEventStream.
type Request struct {
	id         types.Integer
	pending    types.Integer
	basetime   types.DateTime
	data       []types.StreamDataElementType
	customData *types.CustomDataType
}

// NewRequest returns the NotifyPeriodicEventStream message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - id: integer, 0 <= val.
//   - pending: integer, 0 <= val.
//   - data: at least one item (1..*).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"id",
			messageNonNegativeType,
			messageNonNegativeRule,
			messageSection,
			fields.Id,
			messageIdMin,
			math.MaxInt32,
		),
		check.Integer(
			"pending",
			messageNonNegativeType,
			messageNonNegativeRule,
			messageSection,
			fields.Pending,
			messagePendingMin,
			math.MaxInt32,
		),
		check.Items(
			"data",
			"StreamDataElementType",
			messageDataRule,
			messageSection,
			len(fields.Data),
			messageDataMinItems,
			messageDataMaxItems,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		id:         fields.Id,
		pending:    fields.Pending,
		basetime:   fields.Basetime,
		data:       clone.Slice(fields.Data),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Id returns id (section 1.54): "Id of stream."
func (r Request) Id() types.Integer {
	return r.id
}

// Pending returns pending (section 1.54): "Number of data elements still
// pending to be sent."
func (r Request) Pending() types.Integer {
	return r.pending
}

// Basetime returns basetime (section 1.54): "Base timestamp to add to time
// offset of values."
func (r Request) Basetime() types.DateTime {
	return r.basetime
}

// Data returns a copy of data (section 1.54): "Variable part of stream data" It
// copies the list on each call: call it once and keep the result.
func (r Request) Data() []types.StreamDataElementType {
	return clone.Slice(r.data)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
