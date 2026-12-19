package setdisplaymessage

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a SetDisplayMessageRequest message (section
// 1.76.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// Message is message, [types.MessageInfoType], 1..1. Spec: "Required.
	// Message to be configured in the Charging Station, to be displayed."
	Message types.MessageInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SetDisplayMessageRequest message. Spec: "This
// contains the field definition of the SetDisplayMessageRequest PDU sent by the
// CSMS to the Charging Station. The CSMS asks the Charging Station to configure
// a new display message that the Charging Station will display (in the future).
// See also O01 - Set Display Message, O02 - Set Display Message for Transaction
// and O06 - Replace Display Message"
//
// Fields: message ([types.MessageInfoType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.76.1
// SetDisplayMessageRequest.
type Request struct {
	message    types.MessageInfoType
	customData *types.CustomDataType
}

// NewRequest returns the SetDisplayMessageRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - message: a value built by [types.NewMessageInfoType], not the zero value
//     MessageInfoType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Class(
			"message",
			fields.Message,
			types.NewMessageInfoType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		message:    fields.Message,
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Message returns message (section 1.76.1): "Message to be configured in the
// Charging Station, to be displayed."
func (r Request) Message() types.MessageInfoType {
	return r.message
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
