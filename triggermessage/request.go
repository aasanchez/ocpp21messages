package triggermessage

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// TriggerMessageRequest.
	requestSection = "Messages 1.85.1"
	// requestRequestedMessageRule is the description of requestedMessage in
	// section 1.85.1.
	requestRequestedMessageRule = "Required. Type of message to be triggered."
)

// RequestFields holds the fields of a TriggerMessageRequest message (section
// 1.85.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// RequestedMessage is requestedMessage, [types.MessageTriggerEnumType],
	// 1..1. Spec: "Required. Type of message to be triggered."
	RequestedMessage types.MessageTriggerEnumType
	// CustomTrigger is customTrigger, string[0..50], 0..1. Spec: "Optional.
	// (2.1) When requestedMessage = CustomTrigger this will trigger sending the
	// corresponding message in field customTrigger, if supported by Charging
	// Station."
	CustomTrigger *types.String50
	// Evse is evse, [types.EVSEType], 0..1. Spec: "Optional. Can be used to
	// specifiy the EVSE and Connector if required for the message which needs
	// to be sent."
	Evse *types.EVSEType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 TriggerMessageRequest message. Spec: "This contains
// the field definition of the TriggerMessageRequest PDU sent by the CSMS to the
// Charging Station."
//
// Fields: requestedMessage ([types.MessageTriggerEnumType], 1..1),
// customTrigger (string[0..50], 0..1), evse ([types.EVSEType], 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.85.1
// TriggerMessageRequest.
type Request struct {
	requestedMessage types.MessageTriggerEnumType
	customTrigger    *types.String50
	evse             *types.EVSEType
	customData       *types.CustomDataType
}

// NewRequest returns the TriggerMessageRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - requestedMessage: required, and a value of
//     [types.MessageTriggerEnumType] (section 3.63). The empty string wraps
//     [types.ErrEmptyValue].
//   - evse: a value built by [types.NewEVSEType], not the zero value
//     EVSEType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"requestedMessage",
			"MessageTriggerEnumType",
			fields.RequestedMessage,
			requestRequestedMessageRule,
			requestSection,
			"Enumerations 3.63",
		),
		check.OptionalClass(
			"evse",
			fields.Evse,
			types.NewEVSEType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		requestedMessage: fields.RequestedMessage,
		customTrigger:    clone.Pointer(fields.CustomTrigger),
		evse:             clone.Pointer(fields.Evse),
		customData:       clone.Pointer(fields.CustomData),
	}, nil
}

// RequestedMessage returns requestedMessage (section 1.85.1): "Type of message
// to be triggered."
func (r Request) RequestedMessage() types.MessageTriggerEnumType {
	return r.requestedMessage
}

// CustomTrigger returns a copy of customTrigger (section 1.85.1), or nil if the
// field is absent: "(2.1) When requestedMessage = CustomTrigger this will
// trigger sending the corresponding message in field customTrigger, if
// supported by Charging Station."
func (r Request) CustomTrigger() *types.String50 {
	return clone.Pointer(r.customTrigger)
}

// Evse returns a copy of evse (section 1.85.1), or nil if the field is absent:
// "Can be used to specifiy the EVSE and Connector if required for the message
// which needs to be sent."
func (r Request) Evse() *types.EVSEType {
	return clone.Pointer(r.evse)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
