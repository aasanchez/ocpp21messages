package notifydisplaymessages

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a NotifyDisplayMessagesRequest message
// (section 1.49.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 1..1. Spec: "Required. The id of the
	// GetDisplayMessagesRequest that requested this message."
	RequestId types.Integer
	// Tbc is tbc, boolean, 0..1. Spec: "Optional. 'to be continued' indicator.
	// Indicates whether another part of the report follows in an upcoming
	// NotifyDisplayMessagesRequest message. Default value when omitted is
	// false."
	Tbc *bool
	// MessageInfo is messageInfo, [types.MessageInfoType], 0..*. Spec:
	// "Optional. The requested display message as configured in the Charging
	// Station."
	MessageInfo []types.MessageInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyDisplayMessagesRequest message. Spec: "This
// contains the field definition of the NotifyDisplayMessagesRequest PDU sent by
// the Charging Station to the CSMS."
//
// Fields: requestId (integer, 1..1), tbc (boolean, 0..1), messageInfo
// ([types.MessageInfoType], 0..*), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.49.1
// NotifyDisplayMessagesRequest.
type Request struct {
	requestId   types.Integer
	tbc         *bool
	messageInfo []types.MessageInfoType
	customData  *types.CustomDataType
}

// NewRequest returns the NotifyDisplayMessagesRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - messageInfo: a value built by [types.NewMessageInfoType], not the zero
//     value MessageInfoType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.ClassItems(
			"messageInfo",
			fields.MessageInfo,
			types.NewMessageInfoType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		requestId:   fields.RequestId,
		tbc:         clone.Pointer(fields.Tbc),
		messageInfo: clone.Slice(fields.MessageInfo),
		customData:  clone.Pointer(fields.CustomData),
	}, nil
}

// RequestId returns requestId (section 1.49.1): "The id of the
// GetDisplayMessagesRequest that requested this message."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// Tbc returns a copy of tbc (section 1.49.1), or nil if the field is absent:
// "'to be continued' indicator. Indicates whether another part of the report
// follows in an upcoming NotifyDisplayMessagesRequest message. Default value
// when omitted is false."
func (r Request) Tbc() *bool {
	return clone.Pointer(r.tbc)
}

// MessageInfo returns a copy of messageInfo (section 1.49.1): "The requested
// display message as configured in the Charging Station." It copies the list on
// each call: call it once and keep the result.
func (r Request) MessageInfo() []types.MessageInfoType {
	return clone.Slice(r.messageInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
