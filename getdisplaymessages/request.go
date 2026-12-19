package getdisplaymessages

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// GetDisplayMessagesRequest.
	requestSection = "Messages 1.30.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestIdMin is the smallest value of id (integer, 0 <= val).
	requestIdMin = 0
)

// RequestFields holds the fields of a GetDisplayMessagesRequest message
// (section 1.30.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Id is id, integer, 0 <= val, 0..*. Spec: "Optional. If provided the
	// Charging Station shall return Display Messages of the given ids. This
	// field SHALL NOT contain more ids than set in
	// NumberOfDisplayMessages.maxLimit"
	Id []types.Integer
	// RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this
	// request."
	RequestId types.Integer
	// Priority is priority, [types.MessagePriorityEnumType], 0..1. Spec:
	// "Optional. If provided the Charging Station shall return Display Messages
	// with the given priority only."
	Priority *types.MessagePriorityEnumType
	// State is state, [types.MessageStateEnumType], 0..1. Spec: "Optional. If
	// provided the Charging Station shall return Display Messages with the
	// given state only."
	State *types.MessageStateEnumType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetDisplayMessagesRequest message.
//
// Fields: id (integer, 0 <= val, 0..*), requestId (integer, 1..1), priority
// ([types.MessagePriorityEnumType], 0..1), state ([types.MessageStateEnumType],
// 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.30.1
// GetDisplayMessagesRequest.
type Request struct {
	id         []types.Integer
	requestId  types.Integer
	priority   *types.MessagePriorityEnumType
	state      *types.MessageStateEnumType
	customData *types.CustomDataType
}

// NewRequest returns the GetDisplayMessagesRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - id: integer, 0 <= val for each item.
//   - priority: a value of [types.MessagePriorityEnumType] (section 3.61).
//   - state: a value of [types.MessageStateEnumType] (section 3.62).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.IntegerItems(
			"id",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.Id,
			requestIdMin,
			math.MaxInt32,
		),
		check.OptionalEnum(
			"priority",
			"MessagePriorityEnumType",
			fields.Priority,
			"Enumerations 3.61",
		),
		check.OptionalEnum(
			"state",
			"MessageStateEnumType",
			fields.State,
			"Enumerations 3.62",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		id:         clone.Slice(fields.Id),
		requestId:  fields.RequestId,
		priority:   clone.Pointer(fields.Priority),
		state:      clone.Pointer(fields.State),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Id returns a copy of id (section 1.30.1): "If provided the Charging Station
// shall return Display Messages of the given ids. This field SHALL NOT contain
// more ids than set in NumberOfDisplayMessages.maxLimit" It copies the list on
// each call: call it once and keep the result.
func (r Request) Id() []types.Integer {
	return clone.Slice(r.id)
}

// RequestId returns requestId (section 1.30.1): "The Id of this request."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// Priority returns a copy of priority (section 1.30.1), or nil if the field is
// absent: "If provided the Charging Station shall return Display Messages with
// the given priority only."
func (r Request) Priority() *types.MessagePriorityEnumType {
	return clone.Pointer(r.priority)
}

// State returns a copy of state (section 1.30.1), or nil if the field is
// absent: "If provided the Charging Station shall return Display Messages with
// the given state only."
func (r Request) State() *types.MessageStateEnumType {
	return clone.Pointer(r.state)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
